package ai

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/JawherKl/backend/internal/config"
	"github.com/JawherKl/backend/internal/types"
)

// Client manages communication with OpenRouter API
type Client struct {
	config     *config.Config
	httpClient *http.Client
}

// NewClient creates a new AI client
func NewClient(cfg *config.Config) *Client {
	return &Client{
		config: cfg,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// OpenRouterRequest matches OpenRouter API specification
type OpenRouterRequest struct {
	Model       string    `json:"model"`
	Messages    []Message `json:"messages"`
	MaxTokens   int       `json:"max_tokens,omitempty"`
	Temperature float64   `json:"temperature,omitempty"`
}

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// OpenRouterResponse handles API response
type OpenRouterResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
	Error struct {
		Message string `json:"message"`
	} `json:"error"`
	Model string `json:"model"`
}

// GetExplanation sends vulnerability to OpenRouter for AI explanation
func (c *Client) GetExplanation(vuln types.Vulnerability, originalCode, language, modelOverride string) (string, string, error) {
	prompt := c.createSecurityPrompt(vuln, originalCode, language)
	
	// Use override model if provided, otherwise use configured model
	modelToUse := c.config.PreferredModel
	if modelOverride != "" {
		if fullModel, exists := config.ModelMapping[modelOverride]; exists {
			modelToUse = fullModel
		} else {
			modelToUse = modelOverride // Allow direct model IDs too
		}
	}
	
	content, err := c.queryOpenRouter(prompt, modelToUse)
	return content, modelToUse, err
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

// queryOpenRouter handles actual API call to OpenRouter
func (c *Client) queryOpenRouter(prompt string, model string) (string, error) {
	reqBody := OpenRouterRequest{
		Model: model,
		Messages: []Message{
			{
				Role:    "system",
				Content: "You are a helpful security-focused programming assistant.",
			},
			{
				Role:    "user",
				Content: prompt,
			},
		},
		MaxTokens:   1000,
		Temperature: 0.3,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequest(
		"POST", 
		"https://openrouter.ai/api/v1/chat/completions", 
		bytes.NewBuffer(jsonData),
	)
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+c.config.OpenRouterAPIKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("HTTP-Referer", "https://github.com/JawherKl/sentinel-ai")
	req.Header.Set("X-Title", "Sentinel AI Security Scanner")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		var errResp OpenRouterResponse
		if json.Unmarshal(bodyBytes, &errResp) == nil && errResp.Error.Message != "" {
			return "", fmt.Errorf("OpenRouter API error (%d): %s", resp.StatusCode, errResp.Error.Message)
		}
		return "", fmt.Errorf("OpenRouter API error (%d): %s", resp.StatusCode, string(bodyBytes))
	}

	var result OpenRouterResponse
	if err := json.Unmarshal(bodyBytes, &result); err != nil {
		return "", fmt.Errorf("failed to parse response JSON: %w", err)
	}

	if len(result.Choices) == 0 || result.Choices[0].Message.Content == "" {
		return "", fmt.Errorf("no content returned from AI model %s", result.Model)
	}

	return result.Choices[0].Message.Content, nil
}