package config

import (
	"fmt"
	"os"
	"strings"
	"log"
	"strconv"
	
	"github.com/joho/godotenv"
)

var ModelMapping = map[string]string{
	"deepseek": "deepseek/deepseek-chat-v3.1",
	"grok":     "x-ai/grok-code-fast-1",
	"qwen":     "qwen/qwen3-coder",
	"glm":      "z-ai/glm-4.5-air",
}


type Config struct {
	OpenRouterAPIKey string
	PreferredModel   string
	CacheTTLHours    int        // New: Cache time-to-live in hours
	RateLimitRPM     int        // New: Rate limit requests per minute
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

	// Default cache TTL (24 hours)
	cacheTTL := 24
	if ttlStr := os.Getenv("CACHE_TTL_HOURS"); ttlStr != "" {
		if ttl, err := strconv.Atoi(ttlStr); err == nil {
			cacheTTL = ttl
		}
	}
	
	// Default rate limit (60 requests per minute)
	rateLimit := 60
	if limitStr := os.Getenv("RATE_LIMIT_RPM"); limitStr != "" {
		if limit, err := strconv.Atoi(limitStr); err == nil {
			rateLimit = limit
		}
	}

	// Resolve simple name to full model identifier
	fullModel, exists := ModelMapping[model]
	if !exists {
		// If it's not a simple name, use it as-is (could be a full model ID)
		fullModel = model
	}

	return &Config{
		OpenRouterAPIKey: apiKey,
		PreferredModel:   fullModel,
		CacheTTLHours:    cacheTTL,
		RateLimitRPM:     rateLimit,
	}, nil
}

// GetSimpleModelName returns the simple name for the current model
func (c *Config) GetSimpleModelName() string {
	for simpleName, fullName := range ModelMapping {
		if fullName == c.PreferredModel {
			return simpleName
		}
	}
	// If not found in mapping, return the full name
	return c.PreferredModel
}

func (c *Config) GetModelDisplayName() string {
	parts := strings.Split(c.PreferredModel, "/")
	if len(parts) > 1 {
		return parts[1]
	}
	return c.PreferredModel
}

// GetAvailableModels returns list of available simple model names
func GetAvailableModels() []string {
	models := make([]string, 0, len(ModelMapping))
	for model := range ModelMapping {
		models = append(models, model)
	}
	return models
}