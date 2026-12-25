package http

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"math/rand/v2"
	"net/http"
	"sync"
	"syscall"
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
// By default, it allows 10 requests per minute, retries temporary failures up to 5 times with a base
// delay of 2 seconds, and uses an HTTP client with a 30 second timeout
func NewRateLimitedClient(opts ...Option[*RateLimitedClient]) *RateLimitedClient {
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
//
// It retries 429, 502, 503 and 504 responses and dropped connections. Each retry waits for the
// exponential backoff or the server's Retry-After, whichever is longer. After a 429 every request
// of this client is held back for that delay, otherwise only the failed one waits. Timeouts are not
// retried. Use ctx to bound the wait
// It returns the response body as bytes or an error if the request fails
func (c *RateLimitedClient) MakeReq(ctx context.Context, url string) ([]byte, error) {
	for attempt := 0; ; attempt++ {
		// Wait for any pause and for rate limiter permission before making the request
		if err := c.waitTurn(ctx); err != nil {
			return nil, err
		}

		resp, err := c.Client.MakeReq(ctx, url)
		if err == nil {
			return resp, nil
		}
		if !c.retryPolicy.withRetry || !isRetryable(err) {
			return nil, err
		}

		var retryAfter time.Duration
		rateLimited := false
		var apiErr *APIError
		if errors.As(err, &apiErr) {
			retryAfter = apiErr.RetryAfter
			rateLimited = apiErr.StatusCode == http.StatusTooManyRequests
		}

		if attempt >= c.retryPolicy.maxRetries {
			if rateLimited {
				// No retry left, but other requests should still respect the server's delay
				c.pause(retryAfter)
				return nil, fmt.Errorf("max retries exceeded for rate limiting: %w", err)
			}
			return nil, err
		}

		delay := max(c.retryPolicy.delay(attempt), retryAfter)
		if rateLimited {
			c.pause(delay) // waitTurn waits until the pause is over
			continue
		}
		if waitErr := wait(ctx, delay); waitErr != nil {
			// Keep the reason of the retry, it is more useful than the canceled context alone
			return nil, fmt.Errorf("%w (last error: %w)", waitErr, err)
		}
	}
}

// isRetryable reports whether a failed request may succeed if it is sent again: the API is
// limiting requests or temporarily unavailable, or the connection was dropped.
func isRetryable(err error) bool {
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		switch apiErr.StatusCode {
		case http.StatusTooManyRequests, http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout:
			return true
		}
		return false
	}
	return errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) ||
		errors.Is(err, syscall.ECONNRESET) || errors.Is(err, syscall.EPIPE)
}

// delay returns how long to wait before a retry, counting from 0: baseDelay * 2^retry, plus up
// to 25% of jitter so that clients that failed together do not retry together.
func (p RetryPolicy) delay(retry int) time.Duration {
	delay := max(0, p.baseDelay)
	// The limit avoids overflows with a high number of retries
	for i := 0; i < retry && delay < math.MaxInt64/4; i++ {
		delay *= 2
	}
	return delay + rand.N(delay/4+1) //nolint:gosec // jitter does not need a secure source
}

// wait blocks for the given delay or until the context is done
func wait(ctx context.Context, delay time.Duration) error {
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return fmt.Errorf("context canceled during retry wait: %w", ctx.Err())
	}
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
			if err := wait(ctx, delay); err != nil {
				return err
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
