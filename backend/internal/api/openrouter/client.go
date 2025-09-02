package openrouter

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const (
	baseURL          = "https://openrouter.ai/api/v1"
	defaultTimeout   = 30 * time.Second
	defaultMaxRetries = 3
)

// Client manages all communication with OpenRouter API
type Client struct {
	config     *Config
	httpClient *http.Client
}

// NewClient creates a new OpenRouter API client
func NewClient(cfg *Config) *Client {
	if cfg.TimeoutSeconds == 0 {
		cfg.TimeoutSeconds = int(defaultTimeout.Seconds())
	}
	if cfg.MaxRetries == 0 {
		cfg.MaxRetries = defaultMaxRetries
	}

	return &Client{
		config: cfg,
		httpClient: &http.Client{
			Timeout: time.Duration(cfg.TimeoutSeconds) * time.Second,
		},
	}
}

// ChatCompletion sends a chat completion request to OpenRouter
func (c *Client) ChatCompletion(request *ChatCompletionRequest) (*ChatCompletionResponse, error) {
	endpoint := fmt.Sprintf("%s/chat/completions", baseURL)
	
	jsonData, err := json.Marshal(request)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	var response *ChatCompletionResponse
	var lastError error

	// Retry logic
	for attempt := 0; attempt < c.config.MaxRetries; attempt++ {
		if attempt > 0 {
			time.Sleep(time.Duration(attempt*500) * time.Millisecond) // Exponential backoff
		}

		response, lastError = c.makeRequest(endpoint, jsonData)
		if lastError == nil {
			return response, nil
		}

		// Check if error is retryable
		if apiErr, ok := lastError.(*APIErrorResponse); ok {
			if apiErr.StatusCode == 429 { // Rate limit
				return nil, &RateLimitError{RetryAfter: "60s"}
			}
			if apiErr.StatusCode >= 400 && apiErr.StatusCode < 500 {
				break // Client errors are not retryable
			}
		}
	}

	return nil, lastError
}

// makeRequest performs the actual HTTP request
func (c *Client) makeRequest(endpoint string, jsonData []byte) (*ChatCompletionResponse, error) {
	req, err := http.NewRequest("POST", endpoint, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+c.config.APIKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("HTTP-Referer", "https://github.com/JawherKl/sentinel-ai")
	req.Header.Set("X-Title", "Sentinel AI Security Scanner")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, &TimeoutError{Operation: "HTTP request"}
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		var apiErr APIError
		if json.Unmarshal(bodyBytes, &apiErr) == nil && apiErr.Error.Message != "" {
			return nil, &APIErrorResponse{
				StatusCode: resp.StatusCode,
				Message:    apiErr.Error.Message,
				Details:    apiErr.Error.Type,
			}
		}
		return nil, &APIErrorResponse{
			StatusCode: resp.StatusCode,
			Message:    "Unknown error",
			Details:    string(bodyBytes),
		}
	}

	var response ChatCompletionResponse
	if err := json.Unmarshal(bodyBytes, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response JSON: %w", err)
	}

	if len(response.Choices) == 0 || response.Choices[0].Message.Content == "" {
		return nil, &APIErrorResponse{
			StatusCode: http.StatusOK,
			Message:    "No content returned from AI model",
			Details:    response.Model,
		}
	}

	return &response, nil
}

// CreateChatRequest creates a properly formatted chat completion request
func (c *Client) CreateChatRequest(model string, messages []Message) *ChatCompletionRequest {
	return &ChatCompletionRequest{
		Model:       model,
		Messages:    messages,
		MaxTokens:   1000,
		Temperature: 0.3,
		Stream:      false,
	}
}

// SimpleCompletion is a convenience method for simple prompts
func (c *Client) SimpleCompletion(prompt string, model string) (string, error) {
	messages := []Message{
		{
			Role:    "system",
			Content: "You are a helpful assistant.",
		},
		{
			Role:    "user",
			Content: prompt,
		},
	}

	request := c.CreateChatRequest(model, messages)
	response, err := c.ChatCompletion(request)
	if err != nil {
		return "", err
	}

	return response.Choices[0].Message.Content, nil
}