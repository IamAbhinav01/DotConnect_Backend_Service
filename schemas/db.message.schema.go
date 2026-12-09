package schemas

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type Attachment struct {
	URL      string `bson:"url"      json:"url"`      
	Type     string `bson:"type"     json:"type"`     // "image" | "audio" | "video" | "file"
	Name     string `bson:"name"     json:"name"`     // e.g. "design.png", "voice.mp3"
	MimeType string `bson:"mimeType" json:"mimeType"` // e.g. "image/png", "audio/mpeg"
	Size     int64  `bson:"size"     json:"size"`     // file size in bytes
}

type Message struct {
	ID          bson.ObjectID `bson:"_id,omitempty" json:"id"`
	WorkspaceID bson.ObjectID   `bson:"workspaceId" json:"workspaceId"`
	ChannelID bson.ObjectID   `bson:"channelId" json:"channelId"`
	SenderID string `bson:"senderId" json:"senderId"`
	SenderAvatar string `bson:"senderAvatar" json:"senderAvatar"`
	Content      string         `bson:"content,omitempty"     json:"content,omitempty"`
	Attachments  []Attachment   `bson:"attachments,omitempty" json:"attachments,omitempty"`
	ReplyToID    *bson.ObjectID `bson:"replyToId,omitempty"   json:"replyToId,omitempty"`
	EditedAt *time.Time `bson:"editedAt,omitempty" json:"editedAt,omitempty"`
	CreatedAt   time.Time         	`bson:"createdAt" json:"createdAt"`
	UpdatedAt   time.Time         	`bson:"updatedAt" json:"updatedAt"`
}