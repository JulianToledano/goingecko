package http

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

// HttpRateLimitedlient is an interface that extends HttpClient to provide rate limiting functionality.
// It adds the ability to query the current rate limit configuration and state.
type HttpRateLimitedlient interface {
	HttpClient
	// GetRateLimitInfo returns the current rate limit configuration and state.
	// It returns:
	//   - limit: The maximum number of requests allowed per second
	//   - burst: The maximum number of requests that can be made in a single burst
	//   - tokens: The current number of available tokens
	GetRateLimitInfo() (limit rate.Limit, burst, tokens int)
}

var (
	_ HttpClient           = &RateLimitedClient{}
	_ HttpRateLimitedlient = &RateLimitedClient{}
)

// RetryPolicy defines the configuration for retrying failed requests.
// It specifies how many times to retry and the base delay between retries.
type RetryPolicy struct {
	// maxRetries is the maximum number of times to retry a failed request
	maxRetries int
	// baseDelay is the initial delay between retries, which will be exponentially increased
	baseDelay time.Duration
	// withRetry is a boolean that indicates if the retry policy should be used
	withRetry bool
}

// defaultRetryPolicy defines the default configuration for retrying failed requests.
// It allows up to 5 retries with an initial delay of 2 seconds between attempts.
// The delay will be exponentially increased for each subsequent retry.
var defaultRetryPolicy = RetryPolicy{
	maxRetries: 5,
	baseDelay:  2 * time.Second,
	withRetry:  true,
}

// RateLimitedClient extends Client to add rate limiting functionality.
// It uses a token bucket rate limiter to control request frequency.
type RateLimitedClient struct {
	Client
	rateLimiter *rate.Limiter
	retryPolicy RetryPolicy

	// mu guards pausedUntil
	mu sync.Mutex
	// pausedUntil is the time before which no request is sent. It is set after
	// a 429 and shared by all the requests of the client.
	pausedUntil time.Time
}

// NewRateLimitedClient creates a new RateLimitedClient with the given options
// By default, it allows 10 requests per minute, retries 429 responses up to 5 times with a base
// delay of 2 seconds, and uses an HTTP client with a 30 second timeout
func NewRateLimitedClient(opts ...option[*RateLimitedClient]) *RateLimitedClient {
	// Conservative default of 10 requests per minute. Without an API key CoinGecko limits
	// requests by IP and publishes no fixed number
	defaultRateLimit := rate.NewLimiter(rate.Limit(10.0/60.0), 1)

	c := &RateLimitedClient{
		rateLimiter: defaultRateLimit,
		retryPolicy: defaultRetryPolicy,
	}

	for _, opt := range opts {
		c = opt(c)
	}

	// Set default HTTP client if none provided
	if c.httpClient == nil {
		c.httpClient = &http.Client{
			Timeout: 30 * time.Second,
		}
	}

	return c
}

// MakeReq makes a GET request to the given URL with the configured client
// It respects the configured rate limit before making the request
// After a 429 response every request of this client is held back for the retry delay, which is
// the exponential backoff or the server's Retry-After, whichever is longer. Use ctx to bound the wait
// It returns the response body as bytes or an error if the request fails
func (c *RateLimitedClient) MakeReq(ctx context.Context, url string) ([]byte, error) {
	for attempt := 0; attempt <= c.retryPolicy.maxRetries; attempt++ {
		// Wait for any pause and for rate limiter permission before making the request
		if err := c.waitTurn(ctx); err != nil {
			return nil, err
		}

		resp, err := c.Client.MakeReq(ctx, url)
		if err != nil {
			if !c.retryPolicy.withRetry {
				return resp, err
			}
			// Check if this is a 429 error (rate limit exceeded)
			var apiErr *APIError
			if errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusTooManyRequests {
				if attempt < c.retryPolicy.maxRetries {
					// Calculate exponential backoff delay
					delay := c.retryPolicy.baseDelay * time.Duration(1<<attempt) // 2s, 4s, 8s, 16s, 32s
					c.pause(max(delay, apiErr.RetryAfter))
					continue // retry once the pause is over
				}
				// No retry left, but other requests should still respect the server's delay
				c.pause(apiErr.RetryAfter)
				// If we've exhausted retries, return the 429 error
				return nil, fmt.Errorf("max retries exceeded for rate limiting: %w", err)
			}
			// For non-429 errors, return immediately
			return nil, err
		}
		// Success, return the response
		return resp, nil
	}

	// This should never be reached, but just in case
	return nil, fmt.Errorf("unexpected error: max retries exceeded")
}

// pause holds back all the requests of the client for the given delay.
// It never shortens a pause already in place.
func (c *RateLimitedClient) pause(delay time.Duration) {
	until := time.Now().Add(delay)

	c.mu.Lock()
	defer c.mu.Unlock()
	if until.After(c.pausedUntil) {
		c.pausedUntil = until
	}
}

// pauseRemaining returns how long requests must still be held back
func (c *RateLimitedClient) pauseRemaining() time.Duration {
	c.mu.Lock()
	defer c.mu.Unlock()
	return time.Until(c.pausedUntil)
}

// waitTurn blocks until the client is not paused and the rate limiter allows a request
func (c *RateLimitedClient) waitTurn(ctx context.Context) error {
	for {
		for delay := c.pauseRemaining(); delay > 0; delay = c.pauseRemaining() {
			timer := time.NewTimer(delay)
			select {
			case <-timer.C:
			case <-ctx.Done():
				timer.Stop()
				return fmt.Errorf("context canceled during retry wait: %w", ctx.Err())
			}
		}

		if err := c.rateLimiter.Wait(ctx); err != nil {
			return fmt.Errorf("rate limiter wait failed: %w", err)
		}

		// Another request may have got a 429 while this one waited for the limiter.
		// If so, start over, so that requests stay spaced out after the pause.
		if c.pauseRemaining() <= 0 {
			return nil
		}
	}
}

// GetRateLimitInfo returns information about the current rate limiter state
func (c *RateLimitedClient) GetRateLimitInfo() (limit rate.Limit, burst, tokens int) {
	if c.rateLimiter == nil {
		return 0, 0, 0
	}

	limit = c.rateLimiter.Limit()
	burst = c.rateLimiter.Burst()
	tokens = int(c.rateLimiter.TokensAt(time.Now()))

	return limit, burst, tokens
}
