package openrouter

import "fmt"

type APIErrorResponse struct {
	StatusCode int
	Message    string
	Details    string
}

func (e *APIErrorResponse) Error() string {
	return fmt.Sprintf("OpenRouter API error (%d): %s - %s", e.StatusCode, e.Message, e.Details)
}

type RateLimitError struct {
	RetryAfter string
}

func (e *RateLimitError) Error() string {
	return fmt.Sprintf("Rate limit exceeded. Retry after: %s", e.RetryAfter)
}

type TimeoutError struct {
	Operation string
}

func (e *TimeoutError) Error() string {
	return fmt.Sprintf("Operation timed out: %s", e.Operation)
}