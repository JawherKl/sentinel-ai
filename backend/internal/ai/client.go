package ai

import (
	"fmt"

	"github.com/JawherKl/backend/internal/api/openrouter"
	"github.com/JawherKl/backend/internal/config"
	"github.com/JawherKl/backend/internal/types"
)

// Client manages AI operations using the OpenRouter API
type Client struct {
	config      *config.Config
	apiClient   *openrouter.Client
	cache       *ExplanationCache
}

// NewClient creates a new AI client
func NewClient(cfg *config.Config) *Client {
	// Debug: Check if config has API key
	fmt.Printf("DEBUG: AI Client Config - API Key present: %t\n", cfg.OpenRouterAPIKey != "")
	fmt.Printf("DEBUG: AI Client Config - Model: %s\n", cfg.PreferredModel)
	
	apiConfig := &openrouter.Config{
		APIKey:         cfg.OpenRouterAPIKey,
		DefaultModel:   cfg.PreferredModel,
		TimeoutSeconds: 30,
		MaxRetries:     3,
	}

	return &Client{
		config:    cfg,
		apiClient: openrouter.NewClient(apiConfig),
		cache:     GetGlobalCache(),
	}
}

// GetExplanation sends vulnerability to OpenRouter for AI explanation
func (c *Client) GetExplanation(vuln types.Vulnerability, originalCode, language, modelOverride string) (string, string, error) {
	prompt := c.createSecurityPrompt(vuln, originalCode, language)
	
	// Generate cache key
	cacheKey := c.cache.GenerateKey(vuln, originalCode, language)

	// Check cache first
	if cached, found := c.cache.Get(cacheKey); found {
		return cached.Explanation, cached.ModelUsed, nil
	}
	// Use override model if provided, otherwise use configured model
	modelToUse := c.config.PreferredModel
	if modelOverride != "" {
		if fullModel, exists := config.ModelMapping[modelOverride]; exists {
			modelToUse = fullModel
		} else {
			modelToUse = modelOverride
		}
	}
	
	// Create messages for the API
	messages := []openrouter.Message{
		{
			Role:    "system",
			Content: "You are a helpful security-focused programming assistant.",
		},
		{
			Role:    "user",
			Content: prompt,
		},
	}

	// Use the new API client
	request := c.apiClient.CreateChatRequest(modelToUse, messages)
	response, err := c.apiClient.ChatCompletion(request)
	if err != nil {
		return "", modelToUse, fmt.Errorf("API request failed: %w", err)
	}

	if len(response.Choices) == 0 {
		return "", modelToUse, fmt.Errorf("no response from AI model %s", modelToUse)
	}

	// Cache the result
	c.cache.Set(cacheKey, response.Choices[0].Message.Content, modelToUse)

	return response.Choices[0].Message.Content, modelToUse, nil
}

// createSecurityPrompt crafts detailed prompt for AI
func (c *Client) createSecurityPrompt(vuln types.Vulnerability, code, language string) string {
	return fmt.Sprintf(`You are a senior security engineer and programming expert. 

VULNERABILITY FOUND:
- Rule: %s
- Title: %s
- Description: %s
- Severity: %s
- Language: %s

CODE SNIPPET:
%s

Please provide:
1. A simple explanation of why this is a security risk
2. A secure code fix or best practice recommendation
3. A brief example of how to exploit this vulnerability

Format your response clearly for a developer.`, 
		vuln.RuleID, vuln.Title, vuln.Description, vuln.Severity, language, code)
}

// HealthCheck verifies the AI API is accessible
func (c *Client) HealthCheck() error {
	testPrompt := "Hello, are you working?"
	_, err := c.apiClient.SimpleCompletion(testPrompt, c.config.PreferredModel)
	return err
}

// GetModelInfo returns information about the current model
func (c *Client) GetModelInfo() string {
	return c.config.GetSimpleModelName()
}

func (c *Client) GetMultipleExplanations(vulnerabilities []types.Vulnerability, originalCode, language, modelOverride string) (map[string]string, string, error) {
	explanations := make(map[string]string)
	var lastModelUsed string
	
	for _, vuln := range vulnerabilities {
		explanation, modelUsed, err := c.GetExplanation(vuln, originalCode, language, modelOverride)
		if err != nil {
			explanations[vuln.GetID()] = fmt.Sprintf("Error getting explanation: %v", err)
			continue
		}
		
		explanations[vuln.GetID()] = explanation
		lastModelUsed = modelUsed
	}
	
	return explanations, lastModelUsed, nil
}