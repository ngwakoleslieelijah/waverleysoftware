package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port           string
	NodeJSBaseURL  string
	AccessToken    string
	RefreshToken   string
	CSRFToken      string
}

func LoadConfig() (*Config, error) {
	if err := godotenv.Load(); err != nil {
		return nil, err
	}

	return &Config{
		Port:           getEnvOrDefault("PORT", "8080"),
		NodeJSBaseURL:  getEnvOrDefault("NODEJS_BASE_URL", "http://localhost:5007"),
		AccessToken:    os.Getenv("ACCESS_TOKEN"),
		RefreshToken:   os.Getenv("REFRESH_TOKEN"),
		CSRFToken:      os.Getenv("CSRF_TOKEN"),
	}, nil
}

func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}