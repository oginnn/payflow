package config

import (
	"log"
	"os"
)

type Config struct {
	RabbitMQURL string
}

func Load() *Config {
	val := os.Getenv("RABBITMQ_URL")
	if val == "" {
		log.Fatalf("environment variable RABBITMQ_URL is required")
	}
	return &Config{
		RabbitMQURL: val,
	}
}
