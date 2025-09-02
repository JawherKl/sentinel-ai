package openrouter

import (
	"fmt"
	"time"
)

type APIErrorResponse struct {
	StatusCode int
	Message    string
	Details    string
	Retryable  bool
}

func (e *APIErrorResponse) Error() string {
	return fmt.Sprintf("OpenRouter API error (%d): %s - %s", e.StatusCode, e.Message, e.Details)
}

type RateLimitError struct {
	RetryAfter time.Duration
}

func (e *RateLimitError) Error() string {
	return fmt.Sprintf("Rate limit exceeded. Retry after: %v", e.RetryAfter)
}

type TimeoutError struct {
	Operation string
}

func (e *TimeoutError) Error() string {
	return fmt.Sprintf("Operation timed out: %s", e.Operation)
}

type CircuitBreakerError struct {
	Operation string
}

func (e *CircuitBreakerError) Error() string {
	return fmt.Sprintf("Circuit breaker open for operation: %s", e.Operation)
}

func IsRetryableError(err error) bool {
	switch err.(type) {
	case *RateLimitError:
		return true
	case *TimeoutError:
		return true
	case *APIErrorResponse:
		return err.(*APIErrorResponse).Retryable
	default:
		return false
	}
}