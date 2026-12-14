package controllers

import (
	"DotConnect/dto"
	"DotConnect/middlewares"
	"DotConnect/services"
	"DotConnect/utils/response"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
)

type MessageController struct {
	serv services.MessageService
}

func NewMessageController(_s services.MessageService) *MessageController {
	return &MessageController{
		serv: _s,
	}
}

func (cntrl *MessageController) SendMessage(w http.ResponseWriter, r *http.Request) {

	slug := chi.URLParam(r, "slug")
	if slug == "" {
		response.ErrorResponse(w, http.StatusBadRequest, "Workspace slug is required", nil)
		return
	}

	channelID := chi.URLParam(r, "channelId")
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

	msg, err := cntrl.serv.SendMessage(r.Context(), slug, channelID, userID, dtoPayload)
	if err != nil {
		if strings.HasPrefix(err.Error(), "forbidden") {
			response.ErrorResponse(w, http.StatusForbidden, err.Error(), err)
			return
		}
		response.ErrorResponse(w, http.StatusBadRequest, err.Error(), err)
		return
	}
	response.SucessResponse(w, http.StatusAccepted, "Message sent successfully", msg)

}

func (cntrl *MessageController) GetMessages(w http.ResponseWriter, r *http.Request) {

	slug := chi.URLParam(r, "slug")
	if slug == "" {
		response.ErrorResponse(w, http.StatusBadRequest, "Workspace slug is required", nil)
		return
	}

	channelID := chi.URLParam(r, "channelId")
	if channelID == "" {
		response.ErrorResponse(w, http.StatusBadRequest, "Channel ID is required", nil)
		return
	}

	// Get authenticated userID from context (set by AuthMiddleware)
	userID, ok := r.Context().Value(middlewares.UserIDKey).(string)
	if !ok || userID == "" {
		response.ErrorResponse(w, http.StatusUnauthorized, "Unauthorized: user ID missing", nil)
		return
	}

	beforeID := r.URL.Query().Get("before")
	limit, _ := strconv.ParseInt(r.URL.Query().Get("limit"), 10, 64)

	msgs, err := cntrl.serv.GetMessages(r.Context(), slug, channelID, userID, beforeID, limit)
	if err != nil {
		if strings.HasPrefix(err.Error(), "forbidden") {
			response.ErrorResponse(w, http.StatusForbidden, err.Error(), err)
			return
		}
		response.ErrorResponse(w, http.StatusBadRequest, err.Error(), err)
		return
	}
	response.SucessResponse(w, http.StatusAccepted, "Messages fetched successfully", msgs)

}

func (cntrl *MessageController) UpdateMessage(w http.ResponseWriter, r *http.Request) {

	slug := chi.URLParam(r, "slug")
	if slug == "" {
		response.ErrorResponse(w, http.StatusBadRequest, "Workspace slug is required", nil)
		return
	}

	channelID := chi.URLParam(r, "channelId")
	if channelID == "" {
		response.ErrorResponse(w, http.StatusBadRequest, "Channel ID is required", nil)
		return
	}
	messageID := chi.URLParam(r, "messageId")
	if messageID == "" {
		response.ErrorResponse(w, http.StatusBadRequest, "message ID is required", nil)
		return
	}

	dtoPayload, ok := r.Context().Value(middlewares.MessageUpdateContextKey).(dto.UpdateMessageDTO)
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

	msg, err := cntrl.serv.EditMessage(r.Context(), slug, channelID, userID, messageID, dtoPayload)
	if err != nil {
		if strings.HasPrefix(err.Error(), "forbidden") {
			response.ErrorResponse(w, http.StatusForbidden, err.Error(), err)
			return
		}
		response.ErrorResponse(w, http.StatusBadRequest, err.Error(), err)
		return
	}
	response.SucessResponse(w, http.StatusAccepted, "Message updated successfully", msg)

}

func (cntrl *MessageController) DeleteMessage(w http.ResponseWriter, r *http.Request) {

	slug := chi.URLParam(r, "slug")
	if slug == "" {
		response.ErrorResponse(w, http.StatusBadRequest, "Workspace slug is required", nil)
		return
	}

	channelID := chi.URLParam(r, "channelId")
	if channelID == "" {
		response.ErrorResponse(w, http.StatusBadRequest, "Channel ID is required", nil)
		return
	}

	messageID := chi.URLParam(r, "messageId")
	if messageID == "" {
		response.ErrorResponse(w, http.StatusBadRequest, "message ID is required", nil)
		return
	}

	// Get authenticated userID from context (set by AuthMiddleware)
	userID, ok := r.Context().Value(middlewares.UserIDKey).(string)
	if !ok || userID == "" {
		response.ErrorResponse(w, http.StatusUnauthorized, "Unauthorized: user ID missing", nil)
		return
	}

	ok, err := cntrl.serv.DeleteMessage(r.Context(), slug, channelID, userID, messageID)
	if err != nil {
		if strings.HasPrefix(err.Error(), "forbidden") {
			response.ErrorResponse(w, http.StatusForbidden, err.Error(), err)
			return
		}
		response.ErrorResponse(w, http.StatusBadRequest, err.Error(), err)
		return
	}
	response.SucessResponse(w, http.StatusAccepted, "Messages Deleted successfully", ok)

}
