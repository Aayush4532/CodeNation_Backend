package controllers

import (
	"context"
	"time"

	"Codenation/src/models"
	"Codenation/src/services"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func CreateProblem(c *gin.Context) {
	type Body struct {
		Title             string                     `json:"title"`
		Description       string                     `json:"description"`
		Difficulty        string                     `json:"difficulty"`
		Tags              string                     `json:"tags"`
		VisibleTestCases  []models.VisibleTestCase   `json:"visibleTestCases"`
		HiddenTestCases   []models.HiddenTestCase    `json:"hiddenTestCases"`
		StartCode         []models.StartCode         `json:"startCode"`
		ReferenceSolution []models.ReferenceSolution `json:"referenceSolution"`
	}

	var body Body
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	userData, ok := c.Get("user")
	if !ok {
		c.JSON(401, gin.H{"error": "Unauthorized"})
		return
	}
	
	user := userData.(models.User)

	ctx := context.Background()
	for _, sol := range body.ReferenceSolution {
		langId := services.GetLanguageByID(sol.Language)

		var submissions []services.BatchSubmission
		for _, tc := range body.VisibleTestCases {
			submissions = append(submissions, services.BatchSubmission{
				SourceCode:     sol.CompleteCode,
				LanguageId:     langId,
				Stdin:          tc.Input,
				ExpectedOutput: tc.Output,
			})
		}

		tokens, err := services.SubmitBatch(ctx, submissions)
		if err != nil {
			c.JSON(400, gin.H{"error": "Judge batch submit failed", "detail": err.Error()})
			return
		}

		results, err := services.SubmitToken(ctx, tokens)
		if err != nil {
			c.JSON(400, gin.H{"error": "Judge test failed", "detail": err.Error()})
			return
		}

		for _, r := range results {
			if r.StatusId != 3 { 
				c.JSON(400, gin.H{"error": "Reference solution failed on visible testcases"})
				return
			}
		}
	}

	problem := models.Problem{
		ID:                primitive.NewObjectID(),
		Title:             body.Title,
		Description:       body.Description,
		Difficulty:        body.Difficulty,
		Tags:              body.Tags,
		VisibleTestCases:  body.VisibleTestCases,
		HiddenTestCases:   body.HiddenTestCases,
		StartCode:         body.StartCode,
		ReferenceSolution: body.ReferenceSolution,
		ProblemCreator:    user.ID,
		CreatedAt:         time.Now(),
		UpdatedAt:         time.Now(),
	}

	_, err := models.ProblemCollection().InsertOne(ctx, problem)
	if err != nil {
		c.JSON(500, gin.H{"error": "Database error", "detail": err.Error()})
		return
	}

	c.JSON(201, gin.H{"message": "Problem Saved Successfully"})
}

func UpdateProblem(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(400, gin.H{"error": "Missing ID"})
		return
	}

	objId, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid ID"})
		return
	}

	ctx := context.Background()

	var existing models.Problem
	err = models.ProblemCollection().FindOne(ctx, bson.M{"_id": objId}).Decode(&existing)
	if err == mongo.ErrNoDocuments {
		c.JSON(404, gin.H{"error": "Problem not found"})
		return
	} else if err != nil {
		c.JSON(500, gin.H{"error": "DB error", "detail": err.Error()})
		return
	}

	type Body struct {
		Title             string                     `json:"title"`
		Description       string                     `json:"description"`
		Difficulty        string                     `json:"difficulty"`
		Tags              string                     `json:"tags"`
		VisibleTestCases  []models.VisibleTestCase   `json:"visibleTestCases"`
		HiddenTestCases   []models.HiddenTestCase    `json:"hiddenTestCases"`
		StartCode         []models.StartCode         `json:"startCode"`
		ReferenceSolution []models.ReferenceSolution `json:"referenceSolution"`
	}

	var body Body
	if err := c.BindJSON(&body); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	for _, sol := range body.ReferenceSolution {
		langId := services.GetLanguageByID(sol.Language)

		var submissions []services.BatchSubmission
		for _, tc := range body.VisibleTestCases {
			submissions = append(submissions, services.BatchSubmission{
				SourceCode:     sol.CompleteCode,
				LanguageId:     langId,
				Stdin:          tc.Input,
				ExpectedOutput: tc.Output,
			})
		}

		tokens, err := services.SubmitBatch(ctx, submissions)
		if err != nil {
			c.JSON(400, gin.H{"error": "Judge batch submit failed", "detail": err.Error()})
			return
		}

		results, err := services.SubmitToken(ctx, tokens)
		if err != nil {
			c.JSON(400, gin.H{"error": "Judge test failed", "detail": err.Error()})
			return
		}

		for _, r := range results {
			if r.StatusId != 3 {
				c.JSON(400, gin.H{"error": "Reference solution failed tests"})
				return
			}
		}
	}

	update := bson.M{
		"title":             body.Title,
		"description":       body.Description,
		"difficulty":        body.Difficulty,
		"tags":              body.Tags,
		"visibleTestCases":  body.VisibleTestCases,
		"hiddenTestCases":   body.HiddenTestCases,
		"startCode":         body.StartCode,
		"referenceSolution": body.ReferenceSolution,
		"updatedAt":         time.Now(),
	}

	_, err = models.ProblemCollection().UpdateByID(ctx, objId, bson.M{"$set": update})
	if err != nil {
		c.JSON(500, gin.H{"error": "Update failed", "detail": err.Error()})
		return
	}

	c.JSON(200, gin.H{"message": "Problem updated successfully"})
}

func DelProblem(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(400, gin.H{"error": "ID is required"})
		return
	}

	objId, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid ID"})
		return
	}

	res, err := models.ProblemCollection().DeleteOne(context.Background(), bson.M{"_id": objId})
	if err != nil {
		c.JSON(500, gin.H{"error": "DB error", "detail": err.Error()})
		return
	}

	if res.DeletedCount == 0 {
		c.JSON(404, gin.H{"error": "Problem not found"})
		return
	}

	c.JSON(200, gin.H{"message": "Deleted successfully"})
}

func GetProblem(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(400, gin.H{"error": "ID is required"})
		return
	}

	objId, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid ID"})
		return
	}

	ctx := context.Background()

	var problem models.Problem
	err = models.ProblemCollection().FindOne(ctx, bson.M{"_id": objId}).Decode(&problem)
	if err == mongo.ErrNoDocuments {
		c.JSON(404, gin.H{"error": "Problem not found"})
		return
	} else if err != nil {
		c.JSON(500, gin.H{"error": "DB error", "detail": err.Error()})
		return
	}

	c.JSON(200, problem)
}

func GetProblemSet(c *gin.Context) {
	ctx := context.Background()

	opts := options.Find().SetProjection(bson.M{
		"title":      1,
		"difficulty": 1,
		"tags":       1,
	})

	cursor, err := models.ProblemCollection().Find(ctx, bson.M{}, opts)
	if err != nil {
		c.JSON(500, gin.H{"error": "DB error", "detail": err.Error()})
		return
	}
	defer cursor.Close(ctx)

	var problems []bson.M
	if err := cursor.All(ctx, &problems); err != nil {
		c.JSON(500, gin.H{"error": "Cursor error", "detail": err.Error()})
		return
	}

	if len(problems) == 0 {
		c.JSON(404, gin.H{"error": "No problems found"})
		return
	}

	c.JSON(200, problems)
}

func SolvedProblemsByUser(c *gin.Context) {
	userData, ok := c.Get("user")
	if !ok {
		c.JSON(401, gin.H{"error": "Unauthorized"})
		return
	}
	user := userData.(models.User)

	ctx := context.Background()

	var fullUser models.User
	if err := models.UserCollection().FindOne(ctx, bson.M{"_id": user.ID}).Decode(&fullUser); err != nil {
		c.JSON(500, gin.H{"error": "DB error", "detail": err.Error()})
		return
	}

	if len(fullUser.ProblemSolved) == 0 {
		c.JSON(200, []models.Problem{})
		return
	}

	cursor, err := models.ProblemCollection().Find(ctx, bson.M{
		"_id": bson.M{"$in": fullUser.ProblemSolved},
	})
	if err != nil {
		c.JSON(500, gin.H{"error": "DB error", "detail": err.Error()})
		return
	}
	defer cursor.Close(ctx)

	var solved []models.Problem
	if err := cursor.All(ctx, &solved); err != nil {
		c.JSON(500, gin.H{"error": "Cursor error", "detail": err.Error()})
		return
	}

	c.JSON(200, solved)
}

func SubmittedProblemsByUser(c *gin.Context) {
	userData, ok := c.Get("user")
	if !ok {
		c.JSON(401, gin.H{"error": "Unauthorized"})
		return
	}
	user := userData.(models.User)

	pid := c.Param("pid")
	if pid == "" {
		c.JSON(400, gin.H{"error": "Problem ID required"})
		return
	}

	objPid, err := primitive.ObjectIDFromHex(pid)
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid Problem ID"})
		return
	}

	ctx := context.Background()

	cursor, err := models.SubmissionCollection().Find(ctx, bson.M{
		"userId":    user.ID,
		"problemId": objPid,
	})
	if err != nil {
		c.JSON(500, gin.H{"error": "DB error", "detail": err.Error()})
		return
	}
	defer cursor.Close(ctx)

	var subs []models.Submission
	if err := cursor.All(ctx, &subs); err != nil {
		c.JSON(500, gin.H{"error": "Cursor error", "detail": err.Error()})
		return
	}

	if len(subs) == 0 {
		c.JSON(200, gin.H{"message": "No submissions found"})
		return
	}

	c.JSON(200, subs)
}