package main

import (
	"log"

	"users-api/internal/config"
	"users-api/internal/controllers"
	"users-api/internal/database"
	"users-api/internal/repositories"
	"users-api/internal/routes"
	"users-api/internal/services"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()

	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatalf("%v", err)
	}
	log.Println("database connected and migrated")

	userRepository := repositories.NewUserRepository(db)
	userService := services.NewUserService(userRepository)
	userController := controllers.NewUserController(userService)

	router := gin.Default()
	routes.Register(router, userController)

	if err := router.Run(":" + cfg.AppPort); err != nil {
		log.Fatalf("could not start server: %v", err)
	}
}
