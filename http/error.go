package http

import (
	"fmt"
	"time"
)

// APIError is an error returned by the client when the API returns a non-200 status code
type APIError struct {
	StatusCode int
	Body       []byte
	// RetryAfter is how long the server asked to wait before sending another
	// request. It is zero when the response had no usable Retry-After header.
	RetryAfter time.Duration
}

func (e *APIError) Error() string {
	return fmt.Sprintf("api returned status code %d", e.StatusCode)
}

// NewAPIError returns a new APIError
func NewAPIError(status int, body []byte) *APIError {
	return &APIError{
		StatusCode: status,
		Body:       body,
	}
}
