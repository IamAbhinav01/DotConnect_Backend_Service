package repositories

import (
	"DotConnect/schemas"
	"context"
	"errors"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type MessageRepository interface {
	CreateMessage(ctx context.Context,msg *schemas.Message)(*schemas.Message,error)
	GetMessages(ctx context.Context,workspaceId bson.ObjectID,channelId bson.ObjectID,beforeID *bson.ObjectID,limit int64)([] schemas.Message,error)
	GetMessageById(ctx context.Context,workspaceId bson.ObjectID,channelId  bson.ObjectID,messageId bson.ObjectID)(*schemas.Message,error)
	MessageExists(ctx context.Context,workspaceId bson.ObjectID,channelId bson.ObjectID,messageId bson.ObjectID)(bool,error)
	UpdateMessage(ctx context.Context, workspaceId bson.ObjectID, channelId bson.ObjectID, messageId bson.ObjectID, content string) (*schemas.Message, error)
	DeleteMessage(ctx context.Context, workspaceId bson.ObjectID, channelId bson.ObjectID, messageId bson.ObjectID) (bool, error)
}

type MessageRepositoryImpl struct {
	db *mongo.Collection
}

func NewMessageRepository(_db *mongo.Collection) *MessageRepositoryImpl{
	return &MessageRepositoryImpl{
		db: _db,
	}
}

func(repo *MessageRepositoryImpl) CreateMessage(ctx context.Context,msg *schemas.Message)(*schemas.Message,error){
	
	msg.ID = bson.NewObjectID()
	msg.UpdatedAt = time.Now()
	msg.CreatedAt = time.Now()

	_,err := repo.db.InsertOne(ctx,msg)
	if err != nil{
		return nil,fmt.Errorf("Error occured : %w",err)
	}
	return msg,err
}

func(repo *MessageRepositoryImpl)GetMessages(ctx context.Context,workspaceId bson.ObjectID,channelId bson.ObjectID,beforeID *bson.ObjectID,limit int64)([] schemas.Message,error){

	if limit <= 0 || limit > 100{
		limit = 50
	}

	filter := bson.M{
		"workspaceId": workspaceId,
		"channelId":   channelId,
	}

	//cursor pagination , fetch msgds beforeID

	if beforeID != nil {
		filter["_id"] = bson.M{"$lt": *beforeID}
	}

	opts := options.Find().SetSort(bson.D{{Key: "createdAt", Value: -1}}).SetLimit(limit)

	cursor,err := repo.db.Find(ctx,filter,opts)
	if err != nil{
		return nil,fmt.Errorf("Error occured : %w",err)
	}
	defer cursor.Close(ctx)

	messages := make([]schemas.Message, 0)
	if err := cursor.All(ctx, &messages); err != nil {
		return nil, fmt.Errorf("error decoding messages: %w", err)
	}

	return messages, nil
}

func(repo *MessageRepositoryImpl)GetMessageById(ctx context.Context,workspaceId bson.ObjectID,channelId  bson.ObjectID,messageId bson.ObjectID)(*schemas.Message,error){

	filter := bson.M{
		"_id":messageId,
		"workspaceId": workspaceId,
		"channelId":   channelId,
	}

	var msg schemas.Message

	err := repo.db.FindOne(ctx, filter).Decode(&msg)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, fmt.Errorf("message not found")
		}
		return nil, fmt.Errorf("error fetching message: %w", err)
	}

	return &msg, nil
	
}

func(repo *MessageRepositoryImpl)MessageExists(ctx context.Context,workspaceId bson.ObjectID,channelId bson.ObjectID,messageId bson.ObjectID)(bool,error){

	filter := bson.M{
		"_id":messageId,
		"workspaceId": workspaceId,
		"channelId":   channelId,
	}
	count,err := repo.db.CountDocuments(ctx,filter,options.Count().SetLimit(1))
	if err != nil{
		return false,fmt.Errorf("Error occured while checking the message exists")
	}

	if count == 0 {
		return false,fmt.Errorf("No message exists")
	}

	return true,nil
}

func (repo *MessageRepositoryImpl) UpdateMessage(ctx context.Context, workspaceId bson.ObjectID, channelId bson.ObjectID, messageId bson.ObjectID, content string) (*schemas.Message, error) {
	filter := bson.M{
		"_id":         messageId,
		"workspaceId": workspaceId,
		"channelId":   channelId,
	}

	now := time.Now()
	update := bson.M{
		"$set": bson.M{
			"content":   content,
			"editedAt":  now,
			"updatedAt": now,
		},
	}

	opts := options.FindOneAndUpdate().SetReturnDocument(options.After)
	var updated schemas.Message
	err := repo.db.FindOneAndUpdate(ctx, filter, update, opts).Decode(&updated)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, fmt.Errorf("message not found")
		}
		return nil, fmt.Errorf("error updating message: %w", err)
	}

	return &updated, nil
}

func (repo *MessageRepositoryImpl) DeleteMessage(ctx context.Context, workspaceId bson.ObjectID, channelId bson.ObjectID, messageId bson.ObjectID) (bool, error) {
	filter := bson.M{
		"_id":         messageId,
		"workspaceId": workspaceId,
		"channelId":   channelId,
	}

	result, err := repo.db.DeleteOne(ctx, filter)
	if err != nil {
		return false, fmt.Errorf("error deleting message: %w", err)
	}

	if result.DeletedCount == 0 {
		return false, fmt.Errorf("message not found")
	}

	return true, nil
}