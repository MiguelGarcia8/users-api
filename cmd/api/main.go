package main

import (
	"log"
	"net/http"
	"time"

	"users-api/internal/config"
	"users-api/internal/controllers"
	"users-api/internal/database"
	"users-api/internal/middleware"
	"users-api/internal/repositories"
	"users-api/internal/routes"
	"users-api/internal/services"

	"github.com/gin-gonic/gin"
)

const (
	requestsPerSecond = 5
	burstSize         = 10
	maxBodyBytes      = 10 << 10 // 10 KB is plenty for a user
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

	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())

	// Do not trust X-Forwarded-For: clients could fake their IP to bypass the rate limit.
	if err := router.SetTrustedProxies(nil); err != nil {
		log.Fatalf("could not configure proxies: %v", err)
	}

	rateLimiter := middleware.NewRateLimiter(requestsPerSecond, burstSize)
	router.Use(
		middleware.SecurityHeaders(),
		middleware.MaxBodySize(maxBodyBytes),
		rateLimiter.Middleware(),
	)

	routes.Register(router, userController)

	// Timeouts protect against slow connections that keep resources busy.
	server := &http.Server{
		Addr:              ":" + cfg.AppPort,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("could not start server: %v", err)
	}
}
