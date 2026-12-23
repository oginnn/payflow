package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"payflow/notification-service/internal/config"
	"payflow/notification-service/internal/consumer"
)

func main() {
	cfg := config.Load()
	eventConsumer := consumer.NewEventConsumer(cfg.RabbitMQURL)
	defer eventConsumer.Close()

	eventConsumer.Start()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("notification-service shutting down")
}
