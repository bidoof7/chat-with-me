package model

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type Message struct {
	ID        bson.ObjectID `bson:"_id,omitempty" json:"id"`
	Type      string        `bson:"-" json:"type"`
	UserID    string        `bson:"userId" json:"userId"`
	ClientID  string        `bson:"clientId" json:"clientId"`
	Content   string        `bson:"content" json:"content"`
	CreatedAt time.Time     `bson:"createdAt" json:"createdAt"`
}
