package main

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"payflow/auth-service/internal/config"
	"payflow/auth-service/internal/database"
	"payflow/auth-service/internal/handler"
	"payflow/auth-service/internal/middleware"
	"payflow/auth-service/internal/repository"
)

func main() {
	cfg := config.Load()
	db := database.InitDB(cfg.DatabaseURL)
	defer db.Close()

	userRepo := repository.NewUserRepository(db)
	authHandler := handler.NewAuthHandler(userRepo, cfg.JWTSecret)

	r := gin.Default()
	r.Use(middleware.CORS())

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"service": "auth-service", "status": "ok"})
	})
	r.POST("/register", authHandler.Register)
	r.POST("/login", authHandler.Login)
	r.GET("/me", authHandler.Me)

	log.Printf("auth-service running on port: %s", cfg.Port)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}
