package services

import (
	"DotConnect/dto"
	"DotConnect/repositories"
	"DotConnect/schemas"
	"DotConnect/security"
	"DotConnect/utils/constants"
	"context"
	"fmt"
	"strings"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type MessageService interface {
	ChannelContetResolve(ctx context.Context, slug string, channelIDstr string, userID string) (*schemas.WorkSpace, *schemas.Channel, *schemas.WorkspaceMember, *schemas.ChannelMember, error)
	SendMessage(ctx context.Context, slug string, channelIDStr string, senderID string, payload dto.SendMessageDTO) (*schemas.Message, error)
	GetMessages(ctx context.Context, slug string, channelIDstr string, requesterID string, beforeIDstr string, limit int64) ([]schemas.Message, error)
	EditMessage(ctx context.Context, slug string, channelIDstr string, requesterID string, messageIDStr string, payload dto.UpdateMessageDTO) (*schemas.Message, error)
	DeleteMessage(ctx context.Context, slug string, channelIDstr string, requesterID string, messageIDStr string) (bool, error)
}

type MessageServiceImpl struct {
	repo          repositories.MessageRepository
	workspaceRepo repositories.WorkspaceRepository
	channelRepo   repositories.ChannelRepository
}



func NewMessageService(_repo repositories.MessageRepository, _workspaceRepo repositories.WorkspaceRepository, _channelRepo repositories.ChannelRepository) *MessageServiceImpl {
	return &MessageServiceImpl{
		repo:          _repo,
		workspaceRepo: _workspaceRepo,
		channelRepo:   _channelRepo,
	}
}

func (s *MessageServiceImpl) ChannelContetResolve(ctx context.Context, slug string, channelIDstr string, userID string) (*schemas.WorkSpace, *schemas.Channel, *schemas.WorkspaceMember, *schemas.ChannelMember, error) {

	workspace, err := s.workspaceRepo.GetSlug(ctx, slug)
	if err != nil {
		return nil, nil, nil, nil, fmt.Errorf("fetch workspace by slug %q: %w", slug, err)
	}

	var workspaceMember *schemas.WorkspaceMember
	for _, mem := range workspace.Members {
		if mem.UserID == userID {
			workspaceMember = &mem
			break
		}
	}
	if workspaceMember == nil {
		return nil, nil, nil, nil, fmt.Errorf("forbidden: you are not a member of this workspace")
	}

	channelID, err := bson.ObjectIDFromHex(channelIDstr)
	if err != nil {
		return nil, nil, nil, nil, fmt.Errorf("invalid channel id %q", channelIDstr)
	}

	channel, err := s.channelRepo.GetChannel(ctx, workspace.ID, channelID)
	if err != nil {
		return nil, nil, nil, nil, fmt.Errorf("Error occured while fetching the channel : %w", err)
	}

	var channelMember *schemas.ChannelMember
	for _, mem := range channel.Members {
		if mem.UserID == userID {
			channelMember = &mem
			break
		}
	}

	return workspace, channel, workspaceMember, channelMember, nil

}

func (s *MessageServiceImpl) SendMessage(ctx context.Context, slug string, channelIDStr string, senderID string, payload dto.SendMessageDTO) (*schemas.Message, error) {

	workspace, channel, _, channelMem, err := s.ChannelContetResolve(ctx, slug, channelIDStr, senderID)
	if err != nil {
		return nil, err
	}

	if channelMem == nil {
		return nil, fmt.Errorf("forbidden: join the channel before sending messages")
	}

	//Payload -> Attachment,content,replyToID

	content := strings.TrimSpace(payload.Content)
	if content == "" && len(payload.Attachments) == 0 {
		return nil, fmt.Errorf("bad request: message must have text or at least one attachment")
	}

	// send message is of two types
	//1. normal sending
	//2. what is the user is replying to any prev message

	var replyToID *bson.ObjectID

	payload.ReplyToID = strings.TrimSpace(payload.ReplyToID)
	if payload.ReplyToID != "" {
		messageID, err := bson.ObjectIDFromHex(payload.ReplyToID)
		if err != nil {
			return nil, fmt.Errorf("error in format of replyID: %w", err)
		}

		ok, err := s.repo.MessageExists(ctx, workspace.ID, channel.ID, messageID)
		if err != nil {
			return nil, fmt.Errorf("error occurred while checking message existence: %w", err)
		}
		if !ok {
			return nil, fmt.Errorf("bad request: replied message not found in this channel")
		}

		replyToID = &messageID
	}

	// Creates an empty slice (length 0) with pre-allocated capacity for 10 elements
	// s2 := make([]int, 0, 10)

	//i have to make an array to storre theses attachments, so that i can embedd it on to the message schema

	attachments := make([]schemas.Attachment, 0, len(payload.Attachments))
	responseAttachments := make([]schemas.Attachment, 0, len(payload.Attachments))

	for _, obj := range payload.Attachments {
		encryptedURL, err := security.EncryptAttachmentURL(obj.URL)
		if err != nil {
			return nil, err
		}
		attachments = append(attachments, schemas.Attachment{
			URL:      encryptedURL,
			Type:     obj.Type,
			Name:     obj.Name,
			MimeType: obj.MimeType,
			Size:     obj.Size,
		})
		responseAttachments = append(responseAttachments, schemas.Attachment{
			URL:      obj.URL,
			Type:     obj.Type,
			Name:     obj.Name,
			MimeType: obj.MimeType,
			Size:     obj.Size,
		})
	}
	content, err = security.Encryption(content)
	if err != nil {
		return nil, err
	}
	msg := schemas.Message{
		WorkspaceID:  workspace.ID,
		ChannelID:    channel.ID,
		SenderID:     senderID,
		SenderAvatar: "/api/v1/users/" + senderID + "/avatar",
		Content:      content,
		Attachments:  attachments,
		ReplyToID:    replyToID,
	}

	message, err := s.repo.CreateMessage(ctx, &msg)
	if err != nil {
		return nil, fmt.Errorf("error occurred while adding message to database: %w", err)
	}

	message.Attachments = responseAttachments
	return message, err

}

func (s *MessageServiceImpl) GetMessages(ctx context.Context, slug string, channelIDstr string, requesterID string, beforeIDstr string, limit int64) ([]schemas.Message, error) {

	workspace, channel, workspaceMem, channelMem, err := s.ChannelContetResolve(ctx, slug, channelIDstr, requesterID)
	if err != nil {
		return nil, err
	}

	//if ina privtate channel only the members who are there in channel or should be the ones who are workspace owners can view the messages.
	isPublic := channel.Public != nil && *channel.Public
	if !isPublic && channelMem == nil && !constants.Is_Manager(workspaceMem.Role) {
		return nil, fmt.Errorf("forbidden: you do not have access to this private channel")
	}

	//for pagination cursor
	var beforeID *bson.ObjectID
	beforeIDstr = strings.TrimSpace(beforeIDstr)
	if beforeIDstr != "" {
		parsedID, err := bson.ObjectIDFromHex(beforeIDstr)
		if err != nil {
			return nil, fmt.Errorf("invalid before cursor %q", beforeIDstr)
		}
		beforeID = &parsedID
	}

	var messages []schemas.Message

	messages, err = s.repo.GetMessages(ctx, workspace.ID, channel.ID, beforeID, limit)
	if err != nil {
		return nil, fmt.Errorf("error occurred while fetching messages to database: %w", err)
	}
	for i := range messages {
		if messages[i].Content != "" {
			content, err := security.Decryption(messages[i].Content)
			if err == nil {
				messages[i].Content = content
			}
		}
		for j := range messages[i].Attachments {
			url, err := security.DecryptAttachmentURL(messages[i].Attachments[j].URL)
			if err != nil {
				return nil, fmt.Errorf("decrypt attachment URL for message %s: %w", messages[i].ID.Hex(), err)
			}
			messages[i].Attachments[j].URL = url
		}
	}
	return messages, nil
}

func (s *MessageServiceImpl) EditMessage(ctx context.Context, slug string, channelIDstr string, requesterID string, messageIDStr string, payload dto.UpdateMessageDTO) (*schemas.Message, error) {

	workspace, channel, _, _, err := s.ChannelContetResolve(ctx, slug, channelIDstr, requesterID)
	if err != nil {
		return nil, err
	}

	messageID, err := bson.ObjectIDFromHex(messageIDStr)
	if err != nil {
		return nil, fmt.Errorf("invalid message id %q", messageIDStr)
	}

	exsistingMessage, err := s.repo.GetMessageById(ctx, workspace.ID, channel.ID, messageID)
	if err != nil {
		return nil, err
	}
	if exsistingMessage.SenderID != requesterID {
		return nil, fmt.Errorf("forbidden: you can only edit your own messages")
	}

	content := strings.TrimSpace(payload.Content)
	if content == "" {
		return nil, fmt.Errorf("bad request: message content cannot be empty")
	}
	content, err = security.Encryption(content)
	if err != nil {
		return nil, err
	}
	message, err := s.repo.UpdateMessage(ctx, workspace.ID, channel.ID, messageID, content)
	if err != nil {
		return nil, fmt.Errorf("error occurred while editing message to database: %w", err)
	}

	return message, err
}

func (s *MessageServiceImpl) DeleteMessage(ctx context.Context, slug string, channelIDstr string, requesterID string, messageIDStr string) (bool, error) {

	workspace, channel, workspaceMem, channelMem, err := s.ChannelContetResolve(ctx, slug, channelIDstr, requesterID)
	if err != nil {
		return false, err
	}

	//check if the user is a channel admin or a workspace admin or the requestor should be the sender also.

	messageID, err := bson.ObjectIDFromHex(messageIDStr)
	if err != nil {
		return false, fmt.Errorf("invalid message id %q", messageIDStr)
	}

	existingMessage, err := s.repo.GetMessageById(ctx, workspace.ID, channel.ID, messageID)
	if err != nil {
		return false, fmt.Errorf("Error occured while checking if the message exists %w", err)
	}

	isSamePerson := existingMessage.SenderID == requesterID
	isWorkspace_Owner := constants.Is_Manager(workspaceMem.Role)
	isChannel_Admin := channelMem != nil && channelMem.Role == constants.ROLE_ADMIN

	if !(isSamePerson || isWorkspace_Owner || isChannel_Admin) {
		return false, fmt.Errorf("forbidden: only the author, channel admins, or workspace managers can delete this message")
	}
	ok, err := s.repo.DeleteMessage(ctx, workspace.ID, channel.ID, messageID)
	if err != nil {
		return false, fmt.Errorf("Error occured while deleting the message %w", err)
	}

	return ok, nil
}
