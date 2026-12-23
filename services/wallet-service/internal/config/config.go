package config

import (
	"log"
	"os"
)

type Config struct {
	Port        string
	DatabaseURL string
	RabbitMQURL string
	JWTSecret   []byte
}

func Load() *Config {
	return &Config{
		Port:        getEnv("PORT"),
		DatabaseURL: getEnv("DATABASE_URL"),
		RabbitMQURL: getEnv("RABBITMQ_URL"),
		JWTSecret:   []byte(getEnv("JWT_SECRET")),
	}
}

func getEnv(key string) string {
	val := os.Getenv(key)
	if val == "" {
		log.Fatalf("environment variable %s is required", key)
	}
	return val
}
