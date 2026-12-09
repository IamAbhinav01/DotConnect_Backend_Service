package services

import (
	"DotConnect/dto"
	"DotConnect/repositories"
	"DotConnect/schemas"
	"context"
	"fmt"
	"strings"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type MessageService interface {
	ChannelContetResolve(ctx context.Context,slug string,channelIDstr string,userID string)(*schemas.WorkSpace,*schemas.Channel,*schemas.WorkspaceMember,*schemas.ChannelMember,error)
	SendMessage(ctx context.Context,slug string,channelIDStr string,senderID string,payload dto.SendMessageDTO)(*schemas.Message,error)
}

type MessageServiceImpl struct {
	repo repositories.MessageRepository
	workspaceRepo repositories.WorkspaceRepository
	channelRepo repositories.ChannelRepository
}

func NewMessageService(_repo repositories.MessageRepository,_workspaceRepo repositories.WorkspaceRepository,_channelRepo repositories.ChannelRepository) *MessageServiceImpl{
	return &MessageServiceImpl{
		repo: _repo,
		workspaceRepo: _workspaceRepo,
		channelRepo: _channelRepo,
	}
}

func(s *MessageServiceImpl)ChannelContetResolve(ctx context.Context,slug string,channelIDstr string,userID string)(*schemas.WorkSpace,*schemas.Channel,*schemas.WorkspaceMember,*schemas.ChannelMember,error){

	workspace,err := s.workspaceRepo.GetSlug(ctx,slug)
	if err != nil{
		return nil, nil, nil, nil, fmt.Errorf("fetch workspace by slug %q: %w", slug, err)
	}

	var workspaceMember *schemas.WorkspaceMember
	for _,mem := range workspace.Members{
		if mem.UserID == userID{
			workspaceMember = &mem
			break
		}
	}
	if workspaceMember == nil {
		return nil, nil, nil, nil, fmt.Errorf("forbidden: you are not a member of this workspace")
	}

	channelID,err := bson.ObjectIDFromHex(channelIDstr)
	if err != nil{
		return nil, nil, nil, nil, fmt.Errorf("invalid channel id %q", channelIDstr)
	}

	channel,err := s.channelRepo.GetChannel(ctx,workspace.ID,channelID)
	if err != nil{
		return nil, nil, nil, nil, fmt.Errorf("Error occured while fetching the channel : ",err)
	}

	var channelMember *schemas.ChannelMember
	for _,mem := range channel.Members{
		if mem.UserID == userID{
			channelMember = &mem
			break
		}
	}
	
	return workspace,channel,workspaceMember,channelMember,nil

}

func(s *MessageServiceImpl)SendMessage(ctx context.Context,slug string,channelIDStr string,senderID string,payload dto.SendMessageDTO)(*schemas.Message,error){
	
	workspace,channel,_,channelMem,err:=s.ChannelContetResolve(ctx,slug,channelIDStr,senderID)
	if err!=nil{
		return nil,err
	}

	if channelMem == nil {
		return nil,fmt.Errorf("forbidden: join the channel before sending messages")
	}

	//Payload -> Attachment,content,replyToID

	content := strings.TrimSpace(payload.Content)
	if content == "" && len(payload.Attachments) == 0{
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

	s.repo.CreateMessage(ctx,...)

}