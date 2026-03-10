package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DBURL       string
	RabbitMQURL string
	ServerPort  string
}

func LoadConfig(path string) (*Config, error) {
	if err := godotenv.Load(path); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	return &Config{
		DBURL:       os.Getenv("DATABASE_URL"),
		RabbitMQURL: os.Getenv("RABBITMQ_URL"),
		ServerPort:  getEnv("SERVER_PORT", "8080"),
	}, nil
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}
