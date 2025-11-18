package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port         string
	Env          string
	GoogleAPIKey string
}

// Load returns application configuration
func Load() *Config {
	// Load .env file
	if err := godotenv.Load(); err != nil {
		// Don't fail if .env file doesn't exist (useful for production)
		log.Printf("Warning: Error loading .env file: %v", err)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "9000"
	}

	env := os.Getenv("ENV")
	if env == "" {
		env = "development"
	}
	googleAPIKey := os.Getenv("GOOGLE_API_KEY")

	return &Config{
		Port:         port,
		Env:          env,
		GoogleAPIKey: googleAPIKey,
	}
}
