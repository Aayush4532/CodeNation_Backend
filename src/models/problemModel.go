package models

import (
	"time"
	"Codenation/src/config"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

func ProblemCollection() *mongo.Collection {
	return config.Client.Database("Codenation").Collection("problems")
}

type Problem struct {
	ID                primitive.ObjectID  `bson:"_id,omitempty" json:"_id"`
	Title             string              `bson:"title" json:"title"`
	Description       string              `bson:"description" json:"description"`
	Difficulty        string              `bson:"difficulty" json:"difficulty"` // enum: easy, medium, hard
	Tags              string              `bson:"tags" json:"tags"`             // enum: array, linkedList, graph, dp
	VisibleTestCases  []VisibleTestCase   `bson:"visibleTestCases" json:"visibleTestCases"`
	HiddenTestCases   []HiddenTestCase    `bson:"hiddenTestCases" json:"hiddenTestCases"`
	StartCode         []StartCode         `bson:"startCode" json:"startCode"`
	ReferenceSolution []ReferenceSolution `bson:"referenceSolution" json:"referenceSolution"`
	ProblemCreator    primitive.ObjectID  `bson:"problemCreator" json:"problemCreator"`
	CreatedAt         time.Time           `bson:"createdAt" json:"createdAt"`
	UpdatedAt         time.Time           `bson:"updatedAt" json:"updatedAt"`
}

// -------------------- SUB_STRUCTS --------------------

type VisibleTestCase struct {
	Input       string `bson:"input" json:"input"`
	Output      string `bson:"output" json:"output"`
	Explanation string `bson:"explanation" json:"explanation"`
}

type HiddenTestCase struct {
	Input  string `bson:"input" json:"input"`
	Output string `bson:"output" json:"output"`
}

type StartCode struct {
	Language    string `bson:"language" json:"language"`
	InitialCode string `bson:"initialCode" json:"initialCode"`
}

type ReferenceSolution struct {
	Language     string `bson:"language" json:"language"`
	CompleteCode string `bson:"completeCode" json:"completeCode"`
}