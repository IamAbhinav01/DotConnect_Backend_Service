package router

import (
	"DotConnect/controllers"
	"DotConnect/middlewares"

	"github.com/go-chi/chi/v5"
)

type ChannelRouter struct {
	ChannelController *controllers.ChannelController
}

func NewChannelRouter(ctrl *controllers.ChannelController) *ChannelRouter {
	return &ChannelRouter{
		ChannelController: ctrl,
	}
}


func (ws *ChannelRouter) Register(r chi.Router) {
	r.With(middlewares.AuthMiddleware, middlewares.ChannelCreation).Post("/{slug}/channels", ws.ChannelController.CreateChannel)
	r.With(middlewares.AuthMiddleware).Get("/{slug}/channels",ws.ChannelController.GetAllChannels)
	r.With(middlewares.AuthMiddleware).Get("/{slug}/channels/{channelId}", ws.ChannelController.FetchChannel)
	r.With(middlewares.AuthMiddleware).Post("/{slug}/channels/{channelId}/join",ws.ChannelController.JoinChannel)
	r.With(middlewares.AuthMiddleware,middlewares.ChannelMemberValidation).Post("/{slug}/channels/{channelId}/member",ws.ChannelController.AddMemberToChannel)
	r.With(middlewares.AuthMiddleware,middlewares.ChannelMemberValidation).Delete("/{slug}/channels/{channelId}/member",ws.ChannelController.RemoveMemberToChannel)
	r.With(middlewares.AuthMiddleware, middlewares.ChannelMemberValidation).Post("/{slug}/channels/{channelId}/removeMember", ws.ChannelController.RemoveMemberToChannel)
	r.With(middlewares.AuthMiddleware,middlewares.ChannelUpdateValidation).Post("/{slug}/channels/{channelId}/update",ws.ChannelController.ChannelUpdation)
	r.With(middlewares.AuthMiddleware).Delete("/{slug}/channels/{channelId}/delete",ws.ChannelController.DeleteChannel)
	r.With(middlewares.AuthMiddleware).Post("/{slug}/channels/{channelId}/delete",ws.ChannelController.DeleteChannel)
}