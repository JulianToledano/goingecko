package http

import (
	"strings"
	"testing"
)

func TestAPIErrorMessage(t *testing.T) {
	const prefix = "api returned status code 400"
	for body, want := range map[string]string{
		"":                           prefix,
		"{}":                         prefix + ": {}",
		`{"error":"coin not found"}`: prefix + ": coin not found",
		`{"status":{"error_code":429,"error_message":"Rate limit"}}`:                 prefix + ": Rate limit",
		`{"error":{"status":{"error_code":10005,"error_message":"PRO API only"}}}`:   prefix + ": PRO API only",
		`{"errors":[{"status":"404","title":"Not Found"}]}`:                          prefix + ": Not Found",
		`{"timestamp":"now","error_code":10002,"status":{"error_message":"No key"}}`: prefix + ": No key",
		"<html>\n  Bad gateway\n</html>":                                             prefix + ": <html> Bad gateway </html>",
		strings.Repeat("é", 201):                                                     prefix + ": " + strings.Repeat("é", 200) + "...",
	} {
		if got := NewAPIError(400, []byte(body)).Error(); got != want {
			t.Errorf("body %q: Error() = %q, want %q", body, got, want)
		}
	}
}
