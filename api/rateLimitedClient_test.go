package api

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

type tooManyRequestsTransport struct {
	requests int
}

func (t *tooManyRequestsTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	t.requests++
	return &http.Response{
		StatusCode: http.StatusTooManyRequests,
		Header:     make(http.Header),
		Body:       io.NopCloser(strings.NewReader("{}")),
		Request:    req,
	}, nil
}

// The first retry must wait for the documented 2 second base delay, so only the
// initial request may be sent before the context expires.
func TestDemoApiRateLimitedClientBacksOffAfter429(t *testing.T) {
	transport := &tooManyRequestsTransport{}
	// The high request limit keeps the limiter itself from spacing out retries.
	client := NewDemoApiRateLimitedClient("key", &http.Client{Transport: transport}, 6_000_000)

	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	if _, err := client.Ping(ctx); err == nil {
		t.Fatal("expected an error")
	}
	if transport.requests != 1 {
		t.Fatalf("expected 1 request before the backoff elapsed, got %d", transport.requests)
	}
}
