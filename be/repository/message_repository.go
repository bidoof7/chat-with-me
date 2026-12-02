package repository

import (
	"context"
	"time"

	"github.com/bidoof7/chat-with-me/model"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type MessageRepository struct {
	collection *mongo.Collection
}

func NewMessageRepository(
	db *mongo.Database,
) *MessageRepository {
	return &MessageRepository{
		collection: db.Collection("messages"),
	}
}

func (r *MessageRepository) Save(
	message model.Message,
) error {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	_, err := r.collection.InsertOne(ctx, message)
	return err
}

func (r *MessageRepository) FindLatest(
	limit int64,
) ([]model.Message, error) {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	opts := options.Find().
		SetSort(bson.D{
			{Key: "createdAt", Value: -1},
		}).
		SetLimit(limit)

	cursor, err := r.collection.Find(
		ctx,
		bson.D{},
		opts,
	)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var messages []model.Message

	if err := cursor.All(ctx, &messages); err != nil {
		return nil, err
	}

	// FindLatest lấy mới nhất trước.
	// Đảo lại để FE hiển thị cũ -> mới.
	for i, j := 0, len(messages)-1; i < j; i, j = i+1, j-1 {
		messages[i], messages[j] = messages[j], messages[i]
	}

	if messages == nil {
		messages = []model.Message{}
	}

	return messages, nil
}
