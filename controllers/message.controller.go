package controllers

import (
	"DotConnect/dto"
	"DotConnect/middlewares"
	"DotConnect/services"
	"DotConnect/utils/response"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
)

type MessageController struct {
	serv services.MessageService
}

func NewMessageController(_s services.MessageService) *MessageController{
	return &MessageController{
		serv: _s,
	}
}

func(cntrl *MessageController) SendMessage(w http.ResponseWriter,r *http.Request){

	slug := chi.URLParam(r, "slug")
	if slug == "" {
		response.ErrorResponse(w, http.StatusBadRequest, "Workspace slug is required", nil)
		return
	}

	channelID  := chi.URLParam(r, "channelId")
	if channelID == "" {
		response.ErrorResponse(w, http.StatusBadRequest, "Channel ID is required", nil)
		return
	}
	
	dtoPayload, ok := r.Context().Value(middlewares.MessageContextKey).(dto.SendMessageDTO)
	if !ok {
		response.ErrorResponse(w, http.StatusBadRequest, "Invalid payload in context", nil)
		return
	}

	// Get authenticated userID from context (set by AuthMiddleware)
	userID, ok := r.Context().Value(middlewares.UserIDKey).(string)
	if !ok || userID == "" {
		response.ErrorResponse(w, http.StatusUnauthorized, "Unauthorized: user ID missing", nil)
		return
	}

	msg,err := cntrl.serv.SendMessage(r.Context(),slug,channelID,userID,dtoPayload)
	if err != nil{
		if strings.HasPrefix(err.Error(), "forbidden") {
			response.ErrorResponse(w, http.StatusForbidden, err.Error(), err)
			return
		}
		response.ErrorResponse(w, http.StatusBadRequest, err.Error(), err)
	}
	response.SucessResponse(w,http.StatusAccepted,"Message sent successfully",msg)

}