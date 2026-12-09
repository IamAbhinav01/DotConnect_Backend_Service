package dto

type AttachmentDTO struct {
	URL      string `json:"url" validate:"required"`
	Type     string `json:"type" validate:"required,oneof=image audio video file"`
	Name     string `json:"name" validate:"required,max=300"`
	MimeType string `json:"mimeType" validate:"required"`
	Size     int64  `json:"size" validate:"required,min=1"`
}

type SendMessageDTO struct {
	Content     string          `json:"content" validate:"omitempty,max=4000"`
	Attachments []AttachmentDTO `json:"attachments" validate:"omitempty,max=10,dive"`
	ReplyToID   string          `json:"replyToId" validate:"omitempty"`
}

type UpdateMessageDTO struct{
	Content string          `json:"content" validate:"required,min=1,max=4000"`
}