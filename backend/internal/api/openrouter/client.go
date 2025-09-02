package openrouter

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"time"
	"context"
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
	limiter    *RateLimiter
}

func NewClient(cfg *Config) *Client {
	// Debug: Check API config
	fmt.Printf("DEBUG: OpenRouter Client Config - API Key: %s\n", 
		func() string {
			if cfg.APIKey == "" {
				return "EMPTY!"
			}
			return "SET (" + cfg.APIKey[:4] + "...)"
		}())
	fmt.Printf("DEBUG: OpenRouter Client Config - Model: %s\n", cfg.DefaultModel)
	
	if cfg.TimeoutSeconds == 0 {
		cfg.TimeoutSeconds = int(defaultTimeout.Seconds())
	}
	if cfg.MaxRetries == 0 {
		cfg.MaxRetries = defaultMaxRetries
	}

	return &Client{
		config:     cfg,
		httpClient: &http.Client{
			Timeout: time.Duration(cfg.TimeoutSeconds) * time.Second,
		},
		limiter: GetGlobalRateLimiter(),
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

	// Enhanced retry logic with exponential backoff and jitter
	for attempt := 0; attempt < c.config.MaxRetries; attempt++ {
		if attempt > 0 {
			// Exponential backoff with jitter: 1s, 2s, 4s, etc. ± random jitter
			backoff := time.Duration(1<<uint(attempt)) * time.Second
			jitter := time.Duration(rand.Int63n(500)) * time.Millisecond // ±500ms jitter
			sleepTime := backoff + jitter
			
			time.Sleep(sleepTime)
		}

		response, lastError = c.makeRequest(endpoint, jsonData)
		if lastError == nil {
			return response, nil
		}

		// Check if error is retryable
		if !IsRetryableError(lastError) {
			break // Non-retryable error, break early
		}

		// Handle rate limiting specifically
		if rateLimitErr, ok := lastError.(*RateLimitError); ok {
			time.Sleep(rateLimitErr.RetryAfter)
			continue
		}
	}

	return nil, fmt.Errorf("failed after %d attempts: %w", c.config.MaxRetries, lastError)
}

// makeRequest performs the actual HTTP request
func (c *Client) makeRequest(endpoint string, jsonData []byte) (*ChatCompletionResponse, error) {
	// Wait for rate limiter
	c.limiter.Wait()

	// Debug: Check if API key is present
	if c.config.APIKey == "" {
		return nil, fmt.Errorf("API key is empty")
	}
	
	// Debug: Log the API key (masked for security)
	maskedKey := ""
	if len(c.config.APIKey) > 8 {
		maskedKey = c.config.APIKey[:4] + "..." + c.config.APIKey[len(c.config.APIKey)-4:]
	}
	fmt.Printf("DEBUG: Using API key: %s\n", maskedKey)
	
	req, err := http.NewRequest("POST", endpoint, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Debug: Log the headers being set
	fmt.Printf("DEBUG: Setting Authorization header with API key\n")
	
	req.Header.Set("Authorization", "Bearer "+c.config.APIKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("HTTP-Referer", "https://github.com/JawherKl/sentinel-ai")
	req.Header.Set("X-Title", "Sentinel AI Security Scanner")

	// Debug: Log the full request
	fmt.Printf("DEBUG: Sending request to: %s\n", endpoint)
	fmt.Printf("DEBUG: Headers: %+v\n", req.Header)

	ctx, cancel := context.WithTimeout(context.Background(), c.httpClient.Timeout)
	defer cancel()
	req = req.WithContext(ctx)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			return nil, &TimeoutError{Operation: "HTTP request"}
		}
		return nil, fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	// Classify HTTP errors
	switch resp.StatusCode {
	case http.StatusOK:
		// Process successful response
		var response ChatCompletionResponse
		if err := json.Unmarshal(bodyBytes, &response); err != nil {
			return nil, fmt.Errorf("failed to parse response JSON: %w", err)
		}

		if len(response.Choices) == 0 || response.Choices[0].Message.Content == "" {
			return nil, &APIErrorResponse{
				StatusCode: http.StatusOK,
				Message:    "No content returned from AI model",
				Details:    response.Model,
				Retryable:  false,
			}
		}

		return &response, nil

	case http.StatusTooManyRequests:
		retryAfter := time.Duration(60) * time.Second // Default 60 seconds
		if retryHeader := resp.Header.Get("Retry-After"); retryHeader != "" {
			if seconds, err := time.ParseDuration(retryHeader + "s"); err == nil {
				retryAfter = seconds
			}
		}
		return nil, &RateLimitError{RetryAfter: retryAfter}

	case http.StatusBadRequest, http.StatusUnauthorized, http.StatusForbidden:
		return nil, &APIErrorResponse{
			StatusCode: resp.StatusCode,
			Message:    "Client error - check your API key and parameters",
			Details:    string(bodyBytes),
			Retryable:  false,
		}

	case http.StatusInternalServerError, http.StatusBadGateway, http.StatusServiceUnavailable:
		return nil, &APIErrorResponse{
			StatusCode: resp.StatusCode,
			Message:    "Server error - retry may succeed",
			Details:    string(bodyBytes),
			Retryable:  true,
		}

	default:
		return nil, &APIErrorResponse{
			StatusCode: resp.StatusCode,
			Message:    "Unexpected error",
			Details:    string(bodyBytes),
			Retryable:  resp.StatusCode >= 500, // Retry server errors
		}
	}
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