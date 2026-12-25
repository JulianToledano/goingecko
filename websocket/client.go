package websocket

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"

	coderws "github.com/coder/websocket"
)

const (
	// BaseURL is CoinGecko's websocket endpoint.
	BaseURL = "wss://stream.coingecko.com/v1"

	proAPIKeyHeaderKey = "x-cg-pro-api-key"
	proAPIKeyQueryKey  = "x_cg_pro_api_key"
)

var (
	// ErrMissingAPIKey is returned when the websocket client is missing a Pro API key.
	ErrMissingAPIKey = errors.New("coingecko websocket api key is required")
	// ErrInvalidAuthMode is returned when the websocket client is configured with an unsupported auth mode.
	ErrInvalidAuthMode = errors.New("invalid websocket auth mode")
)

// AuthMode controls how the CoinGecko Pro API key is sent during the websocket handshake.
type AuthMode string

const (
	// AuthModeQuery appends the Pro API key as the x_cg_pro_api_key query parameter.
	// URLs are often logged by proxies, prefer AuthModeHeader when possible.
	AuthModeQuery AuthMode = "query"
	// AuthModeHeader sends the Pro API key in the x-cg-pro-api-key header. This is the default.
	AuthModeHeader AuthMode = "header"
)

// Option configures a websocket client.
type Option func(*Client)

// Client manages websocket connection setup for CoinGecko's streaming API.
type Client struct {
	apiKey     string
	url        string
	authMode   AuthMode
	header     http.Header
	httpClient *http.Client
}

// NewClient creates a websocket client for CoinGecko's streaming API.
func NewClient(apiKey string, opts ...Option) *Client {
	c := &Client{
		apiKey:   strings.TrimSpace(apiKey),
		url:      BaseURL,
		authMode: AuthModeHeader,
	}

	for _, opt := range opts {
		opt(c)
	}

	return c
}

// WithURL configures a custom websocket endpoint.
func WithURL(rawURL string) Option {
	return func(c *Client) {
		if rawURL == "" {
			return
		}
		c.url = rawURL
	}
}

// WithAuthMode configures whether authentication is sent as a query parameter or request header.
func WithAuthMode(mode AuthMode) Option {
	return func(c *Client) {
		c.authMode = mode
	}
}

// WithHeader merges additional headers into the websocket handshake request.
func WithHeader(header http.Header) Option {
	return func(c *Client) {
		if len(header) == 0 {
			return
		}
		if c.header == nil {
			c.header = make(http.Header)
		}
		for key, values := range header {
			for _, value := range values {
				c.header.Add(key, value)
			}
		}
	}
}

// WithHTTPClient configures the HTTP client used during the websocket handshake.
func WithHTTPClient(httpClient *http.Client) Option {
	return func(c *Client) {
		c.httpClient = httpClient
	}
}

// Connect establishes a websocket connection to CoinGecko's streaming API.
func (c *Client) Connect(ctx context.Context) (*Conn, error) {
	if strings.TrimSpace(c.apiKey) == "" {
		return nil, ErrMissingAPIKey
	}

	dialURL, header, err := c.dialConfig()
	if err != nil {
		return nil, err
	}

	opts := &coderws.DialOptions{
		HTTPClient: c.handshakeClient(),
		HTTPHeader: header,
	}

	conn, _, err := coderws.Dial(ctx, dialURL, opts)
	if err != nil {
		return nil, redactKey(err, c.apiKey)
	}

	return &Conn{conn: conn}, nil
}

func (c *Client) dialConfig() (string, http.Header, error) {
	header := cloneHeader(c.header)

	switch c.authMode {
	case AuthModeQuery:
		u, err := url.Parse(c.url)
		if err != nil {
			return "", nil, err
		}
		query := u.Query()
		query.Set(proAPIKeyQueryKey, c.apiKey)
		u.RawQuery = query.Encode()
		return u.String(), header, nil
	case AuthModeHeader:
		header.Set(proAPIKeyHeaderKey, c.apiKey)
		return c.url, header, nil
	default:
		return "", nil, ErrInvalidAuthMode
	}
}

// handshakeClient returns a copy of the configured HTTP client that does not send the API key to
// other hosts. Go removes headers such as Authorization when a redirect leaves the original host,
// but it does not know ours.
func (c *Client) handshakeClient() *http.Client {
	client := http.DefaultClient
	if c.httpClient != nil {
		client = c.httpClient
	}

	clone := *client
	clone.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if client.CheckRedirect != nil {
			if err := client.CheckRedirect(req, via); err != nil {
				return err
			}
		}
		origin := via[0].URL
		if req.URL.Host != origin.Host || (origin.Scheme == "https" && req.URL.Scheme != "https") {
			req.Header.Del(proAPIKeyHeaderKey)
			// With AuthModeQuery the previous URL has the key
			req.Header.Del("Referer")
		}
		return nil
	}
	return &clone
}

// redactedError replaces an error that exposes the API key. The original can be matched with
// errors.Is, but it can not be retrieved.
type redactedError struct {
	msg      string
	original error
	// cause is the part of the original that is safe to unwrap, if any
	cause error
}

func (e *redactedError) Error() string        { return e.msg }
func (e *redactedError) Unwrap() error        { return e.cause }
func (e *redactedError) Is(target error) bool { return errors.Is(e.original, target) }

// Timeout keeps url.Error.Timeout working when its cause is redacted.
func (e *redactedError) Timeout() bool {
	var timeout interface{ Timeout() bool }
	return errors.As(e.original, &timeout) && timeout.Timeout()
}

// redactKey removes the API key from a dial error, which includes the request URL, and from the
// errors it wraps. Errors that do not expose the key are returned as they are.
func redactKey(err error, apiKey string) error {
	secrets := []string{url.QueryEscape(apiKey), apiKey}
	if !exposes(err, secrets) {
		return err
	}

	redact := func(s string) string {
		for _, secret := range secrets {
			s = strings.ReplaceAll(s, secret, "REDACTED")
		}
		return s
	}

	redacted := &redactedError{msg: redact(err.Error()), original: err}
	var urlErr *url.Error
	if errors.As(err, &urlErr) {
		redacted.cause = &url.Error{Op: urlErr.Op, URL: redact(urlErr.URL), Err: redactKey(urlErr.Err, apiKey)}
	}
	return redacted
}

// exposes reports whether the message of err, or of any error it wraps, has one of the secrets.
func exposes(err error, secrets []string) bool {
	if err == nil {
		return false
	}
	for _, secret := range secrets {
		if strings.Contains(err.Error(), secret) {
			return true
		}
	}

	switch e := err.(type) { //nolint:errorlint // every error of the tree is checked
	case interface{ Unwrap() error }:
		return exposes(e.Unwrap(), secrets)
	case interface{ Unwrap() []error }:
		for _, wrapped := range e.Unwrap() {
			if exposes(wrapped, secrets) {
				return true
			}
		}
	}
	return false
}

func cloneHeader(header http.Header) http.Header {
	if header == nil {
		return make(http.Header)
	}
	return header.Clone()
}

// FormatSubscriptionTarget returns the network-scoped identifier CoinGecko expects for on-chain subscriptions.
func FormatSubscriptionTarget(networkID, address string) string {
	return strings.TrimSpace(networkID) + ":" + strings.TrimSpace(address)
}
