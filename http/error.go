package http

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// maxErrorReason is the maximum number of characters of the API's reason shown by APIError.Error
const maxErrorReason = 200

// APIError is an error returned by the client when the API returns a non-200 status code
type APIError struct {
	StatusCode int
	Body       []byte
	// RetryAfter is how long the server asked to wait before sending another
	// request. It is zero when the response had no usable Retry-After header.
	RetryAfter time.Duration
}

// Error returns the status code and, if the response had one, the reason given by the API.
// Long reasons are shortened, Body has the whole response.
func (e *APIError) Error() string {
	msg := fmt.Sprintf("api returned status code %d", e.StatusCode)
	if reason := e.reason(); reason != "" {
		msg += ": " + reason
	}
	return msg
}

// reason returns the error message of the response body in a single line, or the
// start of the body if it has none.
func (e *APIError) reason() string {
	reason := string(e.Body)
	var body any
	if json.Unmarshal(e.Body, &body) == nil {
		if message := findMessage(body); message != "" {
			reason = message
		}
	}

	reason = strings.Join(strings.Fields(reason), " ")
	if runes := []rune(reason); len(runes) > maxErrorReason {
		reason = string(runes[:maxErrorReason]) + "..."
	}
	return reason
}

// findMessage looks for the message in the error formats used by CoinGecko:
//
//	{"error": "coin not found"}
//	{"status": {"error_code": 429, "error_message": "..."}}, also nested in "error"
//	{"errors": [{"status": "404", "title": "Not Found"}]}
func findMessage(value any) string {
	switch v := value.(type) {
	case string:
		return v
	case []any:
		if len(v) > 0 {
			return findMessage(v[0])
		}
	case map[string]any:
		for _, key := range []string{"error_message", "detail", "title", "message"} {
			if message, ok := v[key].(string); ok && message != "" {
				return message
			}
		}
		for _, key := range []string{"error", "errors", "status"} {
			if message := findMessage(v[key]); message != "" {
				return message
			}
		}
	}
	return ""
}

// NewAPIError returns a new APIError
func NewAPIError(status int, body []byte) *APIError {
	return &APIError{
		StatusCode: status,
		Body:       body,
	}
}
