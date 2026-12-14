package router

import (
	"DotConnect/controllers"
	"DotConnect/middlewares"

	"github.com/go-chi/chi/v5"
)

type MessageRouter struct {
	MessageController *controllers.MessageController
}

func NewMessageRouter(ctrl *controllers.MessageController) *MessageRouter {
	return &MessageRouter{
		MessageController: ctrl,
	}
}

func (ws *MessageRouter) Register(r chi.Router) {
	r.With(middlewares.AuthMiddleware, middlewares.MessageCreation).Post("/{slug}/channels/{channelId}/messages", ws.MessageController.SendMessage)
	r.With(middlewares.AuthMiddleware).Get("/{slug}/channels/{channelId}/messages", ws.MessageController.GetMessages)
	r.With(middlewares.AuthMiddleware, middlewares.MessageUpdation).Patch("/{slug}/channels/{channelId}/messages/{messageId}", ws.MessageController.UpdateMessage)
	r.With(middlewares.AuthMiddleware).Delete("/{slug}/channels/{channelId}/messages/{messageId}", ws.MessageController.DeleteMessage)
}
