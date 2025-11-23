package controllers

import (
	"context"
	"time"
	"Codenation/src/models"
	"Codenation/src/services"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func SubmitCode(c *gin.Context) {
	userData, ok := c.Get("user")
	if !ok {
		c.JSON(401, gin.H{"error": "Unauthorized"})
		return
	}
	user := userData.(models.User)

	problemIdStr := c.Param("id")
	if problemIdStr == "" {
		c.JSON(400, gin.H{"error": "Problem ID required"})
		return
	}
	problemObjID, err := primitive.ObjectIDFromHex(problemIdStr)
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid Problem ID"})
		return
	}

	type bodyReq struct {
		Code     string `json:"code" binding:"required"`
		Language string `json:"language" binding:"required"`
	}

	var body bodyReq
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(400, gin.H{"error": "Some field missing"})
		return
	}

	if body.Language == "cpp" {
		body.Language = "c++"
	}

	ctx := context.Background()

	var problem models.Problem
	if err := models.ProblemCollection().FindOne(ctx, bson.M{"_id": problemObjID}).Decode(&problem); err != nil {
		c.JSON(404, gin.H{"error": "Problem not found"})
		return
	}

	sub := models.Submission{
		ID:              primitive.NewObjectID(),
		UserID:          user.ID,
		ProblemID:       problemObjID,
		Code:            body.Code,
		Language:        body.Language,
		Status:          "pending",
		TestCasesTotal:  len(problem.HiddenTestCases),
		TestCasesPassed: 0,
		Runtime:         0,
		Memory:          0,
		ErrorMessage:    "",
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}

	insRes, err := models.SubmissionCollection().InsertOne(ctx, sub)
	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to store submission", "detail": err.Error()})
		return
	}

	langId := services.GetLanguageByID(body.Language)
	var batch []services.BatchSubmission
	for _, tc := range problem.HiddenTestCases {
		batch = append(batch, services.BatchSubmission{
			SourceCode:     body.Code,
			LanguageId:     langId,
			Stdin:          tc.Input,
			ExpectedOutput: tc.Output,
		})
	}

	tokens, err := services.SubmitBatch(ctx, batch)
	if err != nil {
		c.JSON(500, gin.H{"error": "Judge0 batch submit failed", "detail": err.Error()})
		return
	}

	results, err := services.SubmitToken(ctx, tokens)
	if err != nil {
		c.JSON(500, gin.H{"error": "Judge0 result fetch failed", "detail": err.Error()})
		return
	}

	testCasesPassed := 0
	totalRuntimeMs := 0
	maxMemory := 0
	status := "accepted"
	var errorMessage string

	for _, r := range results {
		if r.StatusId == 3 {
			testCasesPassed++
		} else {
			if r.StatusId == 4 {
				status = "error"
			} else {
				status = "wrong"
			}
			if r.Stderr != "" {
				errorMessage = r.Stderr
			} else {
				errorMessage = r.CompileOutput
			}
		}
	}

	update := bson.M{
		"$set": bson.M{
			"status":          status,
			"testCasesPassed": testCasesPassed,
			"runtime":         totalRuntimeMs,
			"memory":          maxMemory,
			"errorMessage":    errorMessage,
			"updatedAt":       time.Now(),
		},
	}

	var insertedID primitive.ObjectID
	switch v := insRes.InsertedID.(type) {
	case primitive.ObjectID:
		insertedID = v
	default:
		insertedID = sub.ID
	}

	if _, err := models.SubmissionCollection().UpdateByID(ctx, insertedID, update); err != nil {
		c.JSON(500, gin.H{"error": "Failed to update submission", "detail": err.Error()})
		return
	}

	if status == "accepted" {
		alreadySolved := false
		for _, pid := range user.ProblemSolved {
			if pid == problemObjID {
				alreadySolved = true
				break
			}
		}
		if !alreadySolved {
			_, _ = models.UserCollection().UpdateByID(ctx, user.ID, bson.M{
				"$push": bson.M{"problemSolved": problemObjID},
				"$set":  bson.M{"updatedAt": time.Now()},
			})
		}
	}

	c.JSON(201, gin.H{
		"accepted":        status == "accepted",
		"totalTestCases":  sub.TestCasesTotal,
		"passedTestCases": testCasesPassed,
		"runtime_ms":      totalRuntimeMs,
		"memory_kb":       maxMemory,
	})
}

func RunCode(c *gin.Context) {
	_, ok := c.Get("user")
	if !ok {
		c.JSON(401, gin.H{"error": "Unauthorized"})
		return
	}

	problemIdStr := c.Param("id")
	if problemIdStr == "" {
		c.JSON(400, gin.H{"error": "Problem ID required"})
		return
	}
	problemObjID, err := primitive.ObjectIDFromHex(problemIdStr)
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid Problem ID"})
		return
	}

	type bodyReq struct {
		Code     string `json:"code" binding:"required"`
		Language string `json:"language" binding:"required"`
	}

	var body bodyReq
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(400, gin.H{"error": "Some field missing"})
		return
	}

	if body.Language == "cpp" {
		body.Language = "c++"
	}

	ctx := context.Background()

	var problem models.Problem
	if err := models.ProblemCollection().FindOne(ctx, bson.M{"_id": problemObjID}).Decode(&problem); err != nil {
		c.JSON(404, gin.H{"error": "Problem not found"})
		return
	}

	langId := services.GetLanguageByID(body.Language)
	var batch []services.BatchSubmission
	for _, tc := range problem.VisibleTestCases {
		batch = append(batch, services.BatchSubmission{
			SourceCode:     body.Code,
			LanguageId:     langId,
			Stdin:          tc.Input,
			ExpectedOutput: tc.Output,
		})
	}

	tokens, err := services.SubmitBatch(ctx, batch)
	if err != nil {
		c.JSON(500, gin.H{"error": "Judge0 batch submit failed", "detail": err.Error()})
		return
	}

	results, err := services.SubmitToken(ctx, tokens)
	if err != nil {
		c.JSON(500, gin.H{"error": "Judge0 result fetch failed", "detail": err.Error()})
		return
	}

	testCasesPassed := 0
	totalRuntimeMs := 0
	maxMemory := 0
	success := true
	var errorMessage string

	for _, r := range results {
		if r.StatusId == 3 {
			testCasesPassed++
		} else {
			success = false
			if r.Stderr != "" {
				errorMessage = r.Stderr
			} else {
				errorMessage = r.CompileOutput
			}
		}
	}

	c.JSON(201, gin.H{
		"success":         success,
		"testCasesPassed": testCasesPassed,
		"totalTestCases":  len(problem.VisibleTestCases),
		"runtime_ms":      totalRuntimeMs,
		"memory_kb":       maxMemory,
		"results":         results,
		"error":           errorMessage,
	})
}
