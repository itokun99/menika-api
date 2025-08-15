package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	ServerPort         string
	DirectusApiUrl     string
	DirectusApiToken   string
	JWTSecretKey       string
	JWTExpirationHours int
}

func Load() *Config {
	if err := godotenv.Load(); err != nil {
		log.Fatalf("Error loading .env file")
	}

	return &Config{
		ServerPort:       getEnv("SERVER_PORT", "8080"),
		DirectusApiUrl:   getEnv("DIRECTUS_API_URL", "http://localhost:8055"),
		DirectusApiToken: getEnv("DIRECTUS_API_TOKEN", ""),
	}
}

func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}

	return fallback
}
