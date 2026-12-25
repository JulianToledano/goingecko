package http

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"strings"
	"syscall"
	"testing"
	"time"

	"golang.org/x/time/rate"
)

// failingTransport fails the first requests with a status or an error, then answers with a 200.
type failingTransport struct {
	failures, status, requests int
	err                        error
	header                     http.Header
}

func (t *failingTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	t.requests++
	status := http.StatusOK
	if t.requests <= t.failures {
		if t.err != nil {
			return nil, t.err
		}
		status = t.status
	}
	return &http.Response{
		StatusCode: status,
		Header:     t.header,
		Body:       io.NopCloser(strings.NewReader("{}")),
		Request:    req,
	}, nil
}

func newRetryClient(transport http.RoundTripper, retries int, delay time.Duration) *RateLimitedClient {
	return NewRateLimitedClient(
		WithHttpClient[*RateLimitedClient](&http.Client{Transport: transport}),
		WithRateLimiter[*RateLimitedClient](rate.NewLimiter(rate.Inf, 1)),
		WithRetryPolicy[*RateLimitedClient](retries, delay),
	)
}

func TestRetriesTemporaryFailures(t *testing.T) {
	for name, tt := range map[string]struct {
		transport failingTransport
		retried   bool
	}{
		"429":              {failingTransport{status: 429}, true},
		"502":              {failingTransport{status: 502}, true},
		"503":              {failingTransport{status: 503}, true},
		"504":              {failingTransport{status: 504}, true},
		"connection reset": {failingTransport{err: fmt.Errorf("read: %w", syscall.ECONNRESET)}, true},
		"broken pipe":      {failingTransport{err: fmt.Errorf("write: %w", syscall.EPIPE)}, true},
		"EOF":              {failingTransport{err: io.EOF}, true},
		"404":              {failingTransport{status: 404}, false},
		"500":              {failingTransport{status: 500}, false},
		"timeout":          {failingTransport{err: context.DeadlineExceeded}, false},
	} {
		t.Run(name, func(t *testing.T) {
			transport := tt.transport
			transport.failures = 2
			_, err := newRetryClient(&transport, 2, time.Millisecond).MakeReq(context.Background(), "http://example.test")

			wantRequests := 1
			if tt.retried {
				wantRequests = 3
			}
			if transport.requests != wantRequests || (err == nil) != tt.retried {
				t.Errorf("got %d requests and error %v, want %d requests", transport.requests, err, wantRequests)
			}
		})
	}
}

func TestRetriesAreLimited(t *testing.T) {
	transport := &failingTransport{failures: 10, status: 503}
	_, err := newRetryClient(transport, 2, time.Millisecond).MakeReq(context.Background(), "http://example.test")

	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != 503 {
		t.Errorf("got error %v, want a 503 APIError", err)
	}
	if transport.requests != 3 {
		t.Errorf("got %d requests, want 3", transport.requests)
	}
}

func TestUnavailableRetryOnlyHoldsItsOwnRequest(t *testing.T) {
	transport := &failingTransport{failures: 1, status: 503, header: http.Header{"Retry-After": {"60"}}}
	c := newRetryClient(transport, 1, time.Millisecond)

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	_, err := c.MakeReq(ctx, "http://example.test")
	var apiErr *APIError
	if !errors.Is(err, context.DeadlineExceeded) || !errors.As(err, &apiErr) {
		t.Fatalf("got error %v, want deadline exceeded and the 503", err)
	}

	if remaining := c.pauseRemaining(); remaining > 0 {
		t.Errorf("other requests are held back for %s", remaining)
	}
}

func TestRetryDelay(t *testing.T) {
	p := RetryPolicy{baseDelay: 2 * time.Second}
	for retry, base := range []time.Duration{2 * time.Second, 4 * time.Second, 8 * time.Second} {
		for i := 0; i < 100; i++ {
			if got := p.delay(retry); got < base || got > base+base/4 {
				t.Fatalf("delay(%d) = %s, want between %s and %s", retry, got, base, base+base/4)
			}
		}
	}
	if got := p.delay(math.MaxInt); got <= 0 {
		t.Errorf("delay overflowed to %s", got)
	}
	if got := (RetryPolicy{baseDelay: -1}).delay(3); got != 0 {
		t.Errorf("negative base delay gave %s, want 0", got)
	}
}
