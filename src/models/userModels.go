package models

import (
	"Codenation/src/config"
	"context"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"time"
)

func UserCollection() *mongo.Collection {
	return config.Client.Database("Codenation").Collection("users")
}

type User struct {
	ID            primitive.ObjectID   `bson:"_id,omitempty" json:"_id"`
	FirstName     string               `bson:"firstName" json:"firstName"`
	LastName      string               `bson:"lastName" json:"lastName,omitempty"`
	EmailId       string               `bson:"emailId" json:"emailId"`
	Age           int                  `bson:"age" json:"age,omitempty"`
	Role          string               `bson:"role" json:"role"` // enum: user/admin
	ProblemSolved []primitive.ObjectID `bson:"problemSolved" json:"problemSolved"`
	Password      string               `bson:"password" json:"-"`
	CreatedAt     time.Time            `bson:"createdAt" json:"createdAt"`
	UpdatedAt     time.Time            `bson:"updatedAt" json:"updatedAt"`
}

func (u *User) SetTimestamps() {
	now := time.Now()
	if u.CreatedAt.IsZero() {
		u.CreatedAt = now
	}
	u.UpdatedAt = now
}

func DeleteUserCascade(ctx context.Context, userID primitive.ObjectID) error {
	_, err := SubmissionCollection().DeleteMany(ctx, map[string]interface{}{
		"userId": userID,
	})
	return err
}
