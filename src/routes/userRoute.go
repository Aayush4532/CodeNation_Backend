package routes

import (
	"Codenation/src/controllers"
	"github.com/gin-gonic/gin"
)

func UserRoutes(r *gin.RouterGroup) {
	r.POST("/register", controllers.Register);
	r.POST("/login", controllers.Login);
	r.POST("/logout", controllers.Logout);
	// r.GET("/u", );
	// r.DELETE("/del_profile", );
}