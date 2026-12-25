package http

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"golang.org/x/time/rate"
)

// throttledTransport answers the first request with a 429 and the rest with a 200.
type throttledTransport struct {
	retryAfter string

	mu    sync.Mutex
	times []time.Time
}

func (t *throttledTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.times = append(t.times, time.Now())

	resp := &http.Response{
		StatusCode: http.StatusOK,
		Header:     make(http.Header),
		Body:       io.NopCloser(strings.NewReader("{}")),
		Request:    req,
	}
	if len(t.times) == 1 {
		resp.StatusCode = http.StatusTooManyRequests
		if t.retryAfter != "" {
			resp.Header.Set("Retry-After", t.retryAfter)
		}
	}
	return resp, nil
}

func newThrottledClient(retryAfter string, limit rate.Limit, retries int, delay time.Duration) (*RateLimitedClient, *throttledTransport) {
	transport := &throttledTransport{retryAfter: retryAfter}
	return NewRateLimitedClient(
		WithHttpClient[*RateLimitedClient](&http.Client{Transport: transport}),
		WithRateLimiter[*RateLimitedClient](rate.NewLimiter(limit, 1)),
		WithRetryPolicy[*RateLimitedClient](retries, delay),
	), transport
}

func TestRetryAfterExtendsBackoff(t *testing.T) {
	c, transport := newThrottledClient("1", rate.Inf, 1, time.Millisecond)

	if _, err := c.MakeReq(context.Background(), "http://example.test"); err != nil {
		t.Fatal(err)
	}
	if gap := transport.times[1].Sub(transport.times[0]); gap < time.Second {
		t.Fatalf("retried after %s, want at least 1s", gap)
	}
}

func Test429PausesOtherRequests(t *testing.T) {
	const delay = 300 * time.Millisecond
	// At this rate the other requests are waiting for the limiter when the 429 arrives.
	c, transport := newThrottledClient("", rate.Every(20*time.Millisecond), 1, delay)

	var wg sync.WaitGroup
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := c.MakeReq(context.Background(), "http://example.test"); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()

	if len(transport.times) != 6 {
		t.Fatalf("got %d requests, want 6", len(transport.times))
	}
	for i, sent := range transport.times[1:] {
		if gap := sent.Sub(transport.times[0]); gap < delay {
			t.Errorf("request %d sent %s after the 429, want at least %s", i+1, gap, delay)
		}
	}
}

func TestPauseRespectsContext(t *testing.T) {
	c, transport := newThrottledClient("60", rate.Inf, 0, time.Millisecond)

	_, err := c.MakeReq(context.Background(), "http://example.test")
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.RetryAfter != time.Minute {
		t.Fatalf("got error %v, want an APIError with RetryAfter 1m", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	if _, err := c.MakeReq(ctx, "http://example.test"); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("got error %v, want deadline exceeded", err)
	}
	if len(transport.times) != 1 {
		t.Fatalf("got %d requests, want 1", len(transport.times))
	}
}

func TestParseRetryAfter(t *testing.T) {
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	for value, want := range map[string]time.Duration{
		"":                    0,
		"soon":                0,
		"-5":                  0,
		"0":                   0,
		"9223372036854775807": 0,
		"60":                  time.Minute,
		now.Add(30 * time.Second).Format(http.TimeFormat): 30 * time.Second,
		now.Add(-time.Minute).Format(http.TimeFormat):     0,
	} {
		if got := parseRetryAfter(value, now); got != want {
			t.Errorf("parseRetryAfter(%q) = %s, want %s", value, got, want)
		}
	}
}

func TestDefaultHTTPClientHasTimeout(t *testing.T) {
	if got := NewClient().httpClient.Timeout; got != 30*time.Second {
		t.Errorf("Client timeout = %s, want 30s", got)
	}
	if got := NewRateLimitedClient().httpClient.Timeout; got != 30*time.Second {
		t.Errorf("RateLimitedClient timeout = %s, want 30s", got)
	}
}

func TestInvalidRateLimitKeepsDefault(t *testing.T) {
	want, _, _ := NewRateLimitedClient().GetRateLimitInfo()
	for name, opt := range map[string]option[*RateLimitedClient]{
		"zero limit":     WithRateLimit[*RateLimitedClient](0),
		"negative limit": WithRateLimit[*RateLimitedClient](-1),
		"nil limiter":    WithRateLimiter[*RateLimitedClient](nil),
	} {
		if got, burst, _ := NewRateLimitedClient(opt).GetRateLimitInfo(); got != want || burst != 1 {
			t.Errorf("%s: limit = %v, burst = %d, want %v and 1", name, got, burst, want)
		}
	}
}

func TestNegativeRetriesStillSendsRequest(t *testing.T) {
	c, transport := newThrottledClient("", rate.Inf, -1, time.Millisecond)

	_, err := c.MakeReq(context.Background(), "http://example.test")
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("got error %v, want a 429 APIError", err)
	}
	if len(transport.times) != 1 {
		t.Fatalf("got %d requests, want 1", len(transport.times))
	}
}
