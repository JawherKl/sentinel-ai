package config

import (
	"fmt"
	"os"
	"strings"
	"log"
	
	"github.com/joho/godotenv"
)

type Config struct {
	OpenRouterAPIKey string
	PreferredModel   string
}

func Load() (*Config, error) {
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found, using default env")
	}

	apiKey := os.Getenv("OPENROUTER_API_KEY")
	if apiKey == "" {
		return nil, fmt.Errorf("OPENROUTER_API_KEY environment variable is required")
	}

	model := os.Getenv("OPENROUTER_MODEL")
	if model == "" {
		model = "deepseek/deepseek-chat-v3.1"
	}

	return &Config{
		OpenRouterAPIKey: apiKey,
		PreferredModel:   model,
	}, nil
}

func (c *Config) GetModelDisplayName() string {
	parts := strings.Split(c.PreferredModel, "/")
	if len(parts) > 1 {
		return parts[1]
	}
	return c.PreferredModel
}