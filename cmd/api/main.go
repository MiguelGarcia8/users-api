package main

import (
	"log"
	"net/http"

	"users-api/internal/config"
	"users-api/internal/database"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()

	if _, err := database.Connect(cfg); err != nil {
		log.Fatalf("%v", err)
	}
	log.Println("database connected and migrated")

	router := gin.Default()

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	if err := router.Run(":" + cfg.AppPort); err != nil {
		log.Fatalf("could not start server: %v", err)
	}
}
