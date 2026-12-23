package main

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"payflow/wallet-service/internal/broker"
	"payflow/wallet-service/internal/config"
	"payflow/wallet-service/internal/database"
	"payflow/wallet-service/internal/handler"
	"payflow/wallet-service/internal/middleware"
	"payflow/wallet-service/internal/repository"
)

func main() {
	cfg := config.Load()
	db := database.InitDB(cfg.DatabaseURL)
	defer db.Close()

	publisher := broker.InitRabbitMQ(cfg.RabbitMQURL)

	walletRepo := repository.NewWalletRepository(db)
	walletHandler := handler.NewWalletHandler(walletRepo, publisher)

	r := gin.Default()
	r.Use(middleware.CORS())

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"service": "wallet-service", "status": "ok"})
	})

	protected := r.Group("/wallet", middleware.Auth(cfg.JWTSecret))
	protected.GET("", walletHandler.GetOrCreateWallet)
	protected.POST("/topup", walletHandler.TopUp)
	protected.POST("/transfer", walletHandler.Transfer)
	protected.GET("/transactions", walletHandler.GetTransactions)

	log.Printf("wallet-service running on port: %s", cfg.Port)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatalf("failed to start wallet-service: %v", err)
	}
}
