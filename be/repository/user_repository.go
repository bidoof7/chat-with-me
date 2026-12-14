package repository

import (
	"context"
	"errors"
	"time"

	"github.com/bidoof7/chat-with-me/model"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type UserRepository struct {
	collection *mongo.Collection
}

func NewUserRepository(db *mongo.Database) *UserRepository {
	return &UserRepository{
		collection: db.Collection("users"),
	}
}

// EnsureIndexes creates indexes required by the users collection.
func (r *UserRepository) EnsureIndexes(ctx context.Context) error {
	_, err := r.collection.Indexes().CreateOne(
		ctx,
		mongo.IndexModel{
			Keys: bson.D{
				{Key: "googleSub", Value: 1},
			},
			Options: options.Index().
				SetUnique(true).
				SetName("unique_google_sub"),
		},
	)

	return err
}

func (r *UserRepository) FindByID(
	ctx context.Context,
	id bson.ObjectID,
) (*model.User, error) {
	var user model.User

	err := r.collection.FindOne(
		ctx,
		bson.M{"_id": id},
	).Decode(&user)

	if err != nil {
		return nil, err
	}

	return &user, nil
}

// FindOrCreateByGoogleSub finds an existing user or creates a new one.
// If the user already exists, their profile information is updated.
func (r *UserRepository) FindOrCreateByGoogleSub(
	ctx context.Context,
	user model.User,
) (*model.User, error) {
	if user.GoogleSub == "" {
		return nil, errors.New("google sub is required")
	}

	now := time.Now()

	filter := bson.M{
		"googleSub": user.GoogleSub,
	}

	update := bson.M{
		"$set": bson.M{
			"email":     user.Email,
			"name":      user.Name,
			"picture":   user.Picture,
			"updatedAt": now,
		},
		"$setOnInsert": bson.M{
			"createdAt": now,
		},
	}

	opts := options.FindOneAndUpdate().
		SetUpsert(true).
		SetReturnDocument(options.After)

	var result model.User

	err := r.collection.FindOneAndUpdate(
		ctx,
		filter,
		update,
		opts,
	).Decode(&result)

	if err != nil {
		return nil, err
	}

	return &result, nil
}
