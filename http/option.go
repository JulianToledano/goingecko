package http

import (
	"net/http"
	"time"

	"golang.org/x/time/rate"
)

type (
	// ClientLike is a constraint interface that defines the common behavior
	// that both Client and RateLimitedClient should have
	ClientLike interface {
		*Client | *RateLimitedClient
	}

	// Option is a generic function type that configures a client instance
	Option[T ClientLike] func(T) T
)

// WithHttpClient returns an option that sets the HTTP client used by the client
func WithHttpClient[T ClientLike](client *http.Client) Option[T] {
	return func(c T) T {
		switch v := any(c).(type) {
		case *Client:
			v.httpClient = client
		case *RateLimitedClient:
			v.httpClient = client
		}
		return c
	}
}

// WithApiHeaderFn returns an option that sets a function to add API headers to requests
func WithApiHeaderFn[T ClientLike](fn ApiHeaderFn) Option[T] {
	return func(c T) T {
		switch v := any(c).(type) {
		case *Client:
			v.apiHeaderSetter = fn
		case *RateLimitedClient:
			v.apiHeaderSetter = fn
		}
		return c
	}
}

// WithRateLimit returns an option that sets a custom rate limiter for RateLimitedClient
// This option only works with RateLimitedClient - it's a no-op for regular Client
// If requestsPerMinute is not positive, the current rate limiter is kept
func WithRateLimit[T ClientLike](requestsPerMinute int) Option[T] {
	return func(c T) T {
		switch v := any(c).(type) {
		case *RateLimitedClient:
			if requestsPerMinute <= 0 {
				return c
			}
			// Convert requests per minute to requests per second for the rate limiter
			rps := rate.Limit(float64(requestsPerMinute) / 60.0)
			v.rateLimiter = rate.NewLimiter(rps, 1)
		case *Client:
			// No-op for regular Client
		}
		return c
	}
}

// WithRateLimiter returns an option that sets a custom rate limiter instance for RateLimitedClient
// This option only works with RateLimitedClient - it's a no-op for regular Client
// If limiter is nil, the current rate limiter is kept
func WithRateLimiter[T ClientLike](limiter *rate.Limiter) Option[T] {
	return func(c T) T {
		if v, ok := any(c).(*RateLimitedClient); ok && limiter != nil {
			v.rateLimiter = limiter
		}
		return c
	}
}

// WithRetryPolicy returns an option that sets a custom retry policy for RateLimitedClient.
// It configures how many times to retry failed requests and the base delay between retries.
// This option only works with RateLimitedClient - it's a no-op for regular Client.
//
// The retry policy uses exponential backoff, where each retry waits longer than the previous one.
// The delay for retry n, counting from 0, is baseDelay * 2^n plus up to 25% of random jitter.
//
// Responses with status 429, 502, 503 or 504 and dropped connections are retried. If the response
// has a Retry-After header asking for a longer delay, that delay is used instead. After a 429 the
// delay applies to all the requests of the client, not only to the one being retried.
//
// For example, with baseDelay=2s, before jitter:
// - First retry: 2s
// - Second retry: 4s
// - Third retry: 8s
// - Fourth retry: 16s
// - Fifth retry: 32s
//
// A negative maxRetries is treated as 0, which disables retries.
func WithRetryPolicy[T ClientLike](maxRetries int, baseDelay time.Duration) Option[T] {
	return func(c T) T {
		if v, ok := any(c).(*RateLimitedClient); ok {
			v.retryPolicy = RetryPolicy{
				maxRetries: max(0, maxRetries),
				baseDelay:  baseDelay,
				withRetry:  true,
			}
		}
		return c
	}
}
