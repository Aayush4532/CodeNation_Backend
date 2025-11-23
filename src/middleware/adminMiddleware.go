package middleware

import (
	"Codenation/src/config"
	"Codenation/src/models"
	"context"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func AdminMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		token, err := c.Cookie("token")
		if err != nil || token == "" {
			c.JSON(401, gin.H{"error": "Token is not present"})
			c.Abort()
			return
		}

		jwtKey := os.Getenv("JWT_KEY")
		parsedToken, err := jwt.Parse(token, func(t *jwt.Token) (interface{}, error) {
			return []byte(jwtKey), nil
		})

		if err != nil || !parsedToken.Valid {
			c.JSON(401, gin.H{"error": "Invalid token"})
			c.Abort()
			return
		}

		claims := parsedToken.Claims.(jwt.MapClaims)

		_id, ok := claims["_id"].(string)
		if !ok {
			c.JSON(401, gin.H{"error": "Invalid token payload"})
			c.Abort()
			return
		}

		objID, err := primitive.ObjectIDFromHex(_id)
		if err != nil {
			c.JSON(401, gin.H{"error": "Invalid user id"})
			c.Abort()
			return
		}

		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		var user models.User
		err = models.UserCollection().FindOne(ctx, bson.M{"_id": objID}).Decode(&user)
		if err != nil {
			c.JSON(401, gin.H{"error": "User doesn't exist"})
			c.Abort()
			return
		}

		if user.Role != "admin" {
			c.JSON(401, gin.H{"error": "User is not admin"})
			c.Abort()
			return
		}

		isBlocked, _ := config.Redis.Exists(ctx, "token:"+token).Result()
		if isBlocked > 0 {
			c.JSON(401, gin.H{"error": "Token is blocklisted"})
			c.Abort()
			return
		}

		c.Set("user", user)
		c.Next()
	}
}
