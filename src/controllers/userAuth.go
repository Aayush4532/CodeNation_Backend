package controllers

import (
	"context"
	"os"
	"time"

	"Codenation/src/config"
	"Codenation/src/models"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"golang.org/x/crypto/bcrypt"
)

func Register(c *gin.Context) {

	type Body struct {
		FirstName string `json:"firstName" binding:"required,min=3,max=20"`
		LastName  string `json:"lastName" binding:"omitempty,min=3,max=20"`
		EmailId   string `json:"emailId" binding:"required,email"`
		Age       int    `json:"age" binding:"omitempty,gte=6,lte=80"`
		Password  string `json:"password" binding:"required"`
	}

	var body Body

	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	count, _ := models.UserCollection().CountDocuments(ctx, bson.M{"emailId": body.EmailId})
	if count > 0 {
		c.JSON(400, gin.H{"error": "Email already exists"})
		return
	}

	// Hash password
	hash, err := bcrypt.GenerateFromPassword([]byte(body.Password), 12)
	if err != nil {
		c.JSON(500, gin.H{"error": "Password hashing failed"})
		return
	}

	now := time.Now()

	user := models.User{
		ID:            primitive.NewObjectID(),
		FirstName:     body.FirstName,
		LastName:      body.LastName,
		EmailId:       body.EmailId,
		Age:           body.Age,
		Password:      string(hash),
		Role:          "user",
		ProblemSolved: []primitive.ObjectID{},
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	_, err = models.UserCollection().InsertOne(ctx, user)
	if err != nil {
		c.JSON(500, gin.H{"error": "Database insert failed"})
		return
	}

	// Token create
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"_id":     user.ID.Hex(),
		"emailId": user.EmailId,
		"role":    user.Role,
		"exp":     time.Now().Add(time.Hour).Unix(),
	})

	tokenString, err := token.SignedString([]byte(os.Getenv("JWT_KEY")))
	if err != nil {
		c.JSON(500, gin.H{"error": "Token generation failed"})
		return
	}

	// Cookie set
	c.SetCookie("token", tokenString, 3600, "/", "", true, true)

	reply := gin.H{
		"_id":       user.ID.Hex(),
		"firstName": user.FirstName,
		"lastName":  user.LastName,
		"emailId":   user.EmailId,
		"age":       user.Age,
		"role":      user.Role,
	}

	c.JSON(201, gin.H{
		"user":    reply,
		"message": "Register Successfully",
	})
}

func Login(c *gin.Context) {

	type Body struct {
		EmailId  string `json:"emailId" binding:"required,email"`
		Password string `json:"password" binding:"required"`
	}

	var body Body

	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(401, gin.H{"error": "Invalid Credentials"})
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var user models.User

	err := models.UserCollection().FindOne(ctx, bson.M{"emailId": body.EmailId}).Decode(&user)
	if err != nil {
		c.JSON(401, gin.H{"error": "Invalid Credentials"})
		return
	}

	if bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(body.Password)) != nil {
		c.JSON(401, gin.H{"error": "Invalid Credentials"})
		return
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"_id":     user.ID.Hex(),
		"emailId": user.EmailId,
		"role":    user.Role,
		"exp":     time.Now().Add(time.Hour).Unix(),
	})

	tokenString, err := token.SignedString([]byte(os.Getenv("JWT_KEY")))
	if err != nil {
		c.JSON(500, gin.H{"error": "Token generation failed"})
		return
	}

	c.SetCookie("token", tokenString, 3600, "/", "", false, true) // abhi ke liye false for testing

	reply := gin.H{
		"_id":       user.ID.Hex(),
		"firstName": user.FirstName,
		"lastName":  user.LastName,
		"emailId":   user.EmailId,
		"age":       user.Age,
		"role":      user.Role,
	}

	c.JSON(200, gin.H{
		"user":    reply,
		"message": "Login Successfully",
	})
}

func Logout(c *gin.Context) {

	token, err := c.Cookie("token")
	if err != nil || token == "" {
		c.JSON(400, gin.H{"error": "No token found"})
		return
	}

	payload, _, _ := jwt.NewParser().ParseUnverified(token, jwt.MapClaims{})
	claims := payload.Claims.(jwt.MapClaims)

	expFloat, ok := claims["exp"].(float64)
	if !ok {
		c.JSON(400, gin.H{"error": "Invalid token format"})
		return
	}

	expTime := time.Unix(int64(expFloat), 0)

	ctx := context.Background()
	config.Redis.Set(ctx, "token:"+token, "Blocked", time.Until(expTime))

	c.SetCookie("token", "", -1, "/", "", true, true)

	c.JSON(200, gin.H{
		"message": "Logged Out Successfully",
	})
}
