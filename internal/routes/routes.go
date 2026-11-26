package routes

import (
	"net/http"

	"users-api/internal/controllers"

	"github.com/gin-gonic/gin"
)

// Register connects every URL with its controller.
func Register(router *gin.Engine, userController *controllers.UserController) {
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	users := router.Group("/api/v1/users")
	{
		users.GET("", userController.GetAll)
		users.GET("/:id", userController.GetByID)
		users.POST("", userController.Create)
		users.PUT("/:id", userController.Update)
		users.DELETE("/:id", userController.Delete)
	}
}
