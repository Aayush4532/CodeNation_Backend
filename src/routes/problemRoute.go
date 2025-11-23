package routes

import (
	"Codenation/src/controllers"
	"Codenation/src/middleware"
	"github.com/gin-gonic/gin"
)

func ProblemRoutes(r *gin.RouterGroup) {

	// ADMIN ROUTES
	admin := r.Group("/")
	admin.Use(middleware.AdminMiddleware())
	{
		admin.POST("create", controllers.CreateProblem)
		admin.PUT("update/:id", controllers.UpdateProblem)
		admin.DELETE("delete/:id", controllers.DelProblem)
	}

	// USER ROUTES
	r.GET("/problemset", controllers.GetProblemSet)
	r.GET("/problem/:id", controllers.GetProblem)
}
