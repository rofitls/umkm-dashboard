package routes

import (
	"go-fin-dashboard/controllers"
	"go-fin-dashboard/middlewares"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func SetupRoutes(r *gin.Engine, db *gorm.DB) {
	api := r.Group("/fin/v1/api")

	// --- PUBLIC ---
	api.POST("/login", controllers.Login)
	api.POST("/upload", controllers.UploadExcel)

	// --- PROTECTED ---
	auth := api.Group("/admin")
	auth.Use(middlewares.AuthMiddlewareWithDB())
	{

	}
}
