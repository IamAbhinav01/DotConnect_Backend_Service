package services

import (
	"DotConnect/repositories"
	"DotConnect/schemas"
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type MessageService interface {
	ChannelContetResolve(ctx context.Context,slug string,channelIDstr string,userID string)(*schemas.WorkSpace,*schemas.Channel,*schemas.WorkspaceMember,*schemas.ChannelMember,error)
	SendMessage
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
