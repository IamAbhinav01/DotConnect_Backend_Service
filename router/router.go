package router

import (
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
)

type AppRouters struct {
	WorkspaceRouter *WorkspaceRouter
	ChannelRouter   *ChannelRouter
	MessageRouter   *MessageRouter
}

func SetupRouter(routers AppRouters) *chi.Mux {

	chiRouter := chi.NewRouter()

	chiRouter.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"https://*", "http://*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS", "PATCH"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token", "x-access-token", "x-idempotency-key"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	workSpaceRouter := chi.NewRouter()
	routers.WorkspaceRouter.Register(workSpaceRouter)

	channelRouter := chi.NewRouter()
	routers.ChannelRouter.Register(channelRouter)
	routers.ChannelRouter.Register(workSpaceRouter)

	messageRouter := chi.NewRouter()
	routers.MessageRouter.Register(messageRouter)
	routers.MessageRouter.Register(workSpaceRouter)

	chiRouter.Mount("/api/v1/workspace", workSpaceRouter)
	chiRouter.Mount("/workspace", workSpaceRouter)
	chiRouter.Mount("/", workSpaceRouter)
	chiRouter.Mount("/channel", channelRouter)
	chiRouter.Mount("/message", messageRouter)

	return chiRouter

}
