package main

import (
	"Codenation/src/config"
	"Codenation/src/controllers"
	"Codenation/src/middleware"
	"Codenation/src/routes"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func init() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}
}

func main() {
	r := gin.Default()
	config.ConnectDB()
	config.ConnectRedis()

	// routes group
	userGroup := r.Group("/user")
	problemGroup := r.Group("/problems")
	routes.UserRoutes(userGroup)
	routes.ProblemRoutes(problemGroup)
	// submissionGroup
	UserOnlyRoute := r.Group("/api")
	UserOnlyRoute.Use(middleware.UserMiddleware())
	{
		UserOnlyRoute.POST("/submit:id", controllers.SubmitCode)
		UserOnlyRoute.POST("/run:id", controllers.RunCode)
	}
	r.Run(":" + os.Getenv("PORT"))
}
