package models

import (
	"time"

	"Codenation/src/config"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

func SubmissionCollection() *mongo.Collection {
	return config.Client.Database("Codenation").Collection("submissions")
}

type Submission struct {
	ID              primitive.ObjectID `bson:"_id,omitempty" json:"_id"`
	UserID          primitive.ObjectID `bson:"userId" json:"userId"`
	ProblemID       primitive.ObjectID `bson:"problemId" json:"problemId"`
	Code            string             `bson:"code" json:"code"`
	Language        string             `bson:"language" json:"language"` // enum: [javascript, c++, java]
	Status          string             `bson:"status" json:"status"`     // enum: [pending, accepted, wrong, error]
	Runtime         int                `bson:"runtime" json:"runtime"`   // milliseconds
	Memory          int                `bson:"memory" json:"memory"`     // kB
	ErrorMessage    string             `bson:"errorMessage" json:"errorMessage"`
	TestCasesPassed int                `bson:"testCasesPassed" json:"testCasesPassed"`
	TestCasesTotal  int                `bson:"testCasesTotal" json:"testCasesTotal"`

	CreatedAt time.Time `bson:"createdAt" json:"createdAt"`
	UpdatedAt time.Time `bson:"updatedAt" json:"updatedAt"`
}

func (s *Submission) SetTimestamps() {
	now := time.Now()
	if s.CreatedAt.IsZero() {
		s.CreatedAt = now
	}
	s.UpdatedAt = now
}
