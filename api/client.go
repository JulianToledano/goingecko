package api

import (
	"net/http"
	"time"

	"github.com/JulianToledano/goingecko/v3/api/assetPlatforms"
	"github.com/JulianToledano/goingecko/v3/api/categories"
	"github.com/JulianToledano/goingecko/v3/api/coins"
	"github.com/JulianToledano/goingecko/v3/api/contract"
	"github.com/JulianToledano/goingecko/v3/api/derivatives"
	"github.com/JulianToledano/goingecko/v3/api/exchangeRates"
	"github.com/JulianToledano/goingecko/v3/api/exchanges"
	"github.com/JulianToledano/goingecko/v3/api/global"
	"github.com/JulianToledano/goingecko/v3/api/key"
	"github.com/JulianToledano/goingecko/v3/api/nfts"
	"github.com/JulianToledano/goingecko/v3/api/onchain"
	"github.com/JulianToledano/goingecko/v3/api/ping"
	"github.com/JulianToledano/goingecko/v3/api/publicTreasury"
	"github.com/JulianToledano/goingecko/v3/api/search"
	"github.com/JulianToledano/goingecko/v3/api/simple"
	"github.com/JulianToledano/goingecko/v3/api/tokenLists"
	"github.com/JulianToledano/goingecko/v3/api/trending"
	geckohttp "github.com/JulianToledano/goingecko/v3/http"
)

const (
	proApiKeyHeaderKey  = "x-cg-pro-api-key"
	demoApiKeyHeaderKey = "x-cg-demo-api-key"
)

// proApiHeader returns a function that sets the Pro API key header on requests
func proApiHeader(apiKey string) geckohttp.ApiHeaderFn {
	return func(r *http.Request) {
		r.Header.Set(proApiKeyHeaderKey, apiKey)
	}
}

// demoApiHeader returns a function that sets the Demo API key header on requests
func demoApiHeader(apiKey string) geckohttp.ApiHeaderFn {
	return func(r *http.Request) {
		r.Header.Set(demoApiKeyHeaderKey, apiKey)
	}
}

// Client wraps the CoinGecko API client functionality
type Client struct {
	*ping.PingClient
	*key.KeyClient
	*simple.SimpleClient
	*coins.CoinsClient
	*contract.ContractClient
	*assetPlatforms.AssetPlatformsClient
	*categories.CategoriesClient
	*publicTreasury.PublicTreasuryClient
	*exchanges.ExchangesClient
	*derivatives.DerivativesClient
	*nfts.NftsClient
	*exchangeRates.ExchangeRatesClient
	*search.SearchClient
	*trending.TrendingClient
	*global.GlobalClient
	*tokenLists.TokenListsClient
	*onchain.OnchainClient
}

// NewClient creates a new Client with the given gecko HTTP client and base URL.
func NewClient(c geckohttp.HttpClient, url string) *Client {
	return newClient(c, url)
}

// NewDefaultClient creates a new Client using the default base URL and an HTTP client with a
// 30 second timeout
func NewDefaultClient() *Client {
	return newClient(
		geckohttp.NewClient(),
		BaseURL,
	)
}

// NewDefaultRateLimitedClient creates a new Client using the default base URL and an HTTP client
// with a 30 second timeout. It is limited to 15 requests per minute, with 5 retry attempts and a
// base delay of 2 seconds between retries.
//
// CoinGecko limits requests without an API key by IP, shared across all users on the same IP, and
// publishes no fixed number. A 429 is therefore still possible below 15 requests per minute.
func NewDefaultRateLimitedClient() *Client {
	return newClient(
		geckohttp.NewRateLimitedClient(
			geckohttp.WithRateLimit[*geckohttp.RateLimitedClient](15),
			geckohttp.WithRetryPolicy[*geckohttp.RateLimitedClient](5, 2*time.Second),
		),
		BaseURL,
	)
}

// NewDemoApiClient creates a new Client configured for the Demo API with the provided API key and HTTP client
func NewDemoApiClient(apiKey string, c *http.Client) *Client {
	return newClient(
		geckohttp.NewClient(
			geckohttp.WithHttpClient[*geckohttp.Client](c),
			geckohttp.WithApiHeaderFn[*geckohttp.Client](demoApiHeader(apiKey)),
		),
		BaseURL,
	)
}

// NewDemoApiRateLimitedClient creates a new Client configured for the Demo API with rate limiting.
// It takes an API key, HTTP client, and rate limiting configuration:
//   - apiKey: The API key for authentication
//   - c: The HTTP client to use for requests
//   - reqPerMinute: Maximum number of requests allowed per minute. The Demo plan allows 100, and
//     failed requests count too. Use a lower value if the key is shared between clients
//
// See https://docs.coingecko.com/docs/errors-and-rate-limits
//
// The client is configured with 5 retry attempts and a base delay of 2 seconds between retries.
func NewDemoApiRateLimitedClient(apiKey string, c *http.Client, reqPerMinute int) *Client {
	return newClient(
		geckohttp.NewRateLimitedClient(
			geckohttp.WithHttpClient[*geckohttp.RateLimitedClient](c),
			geckohttp.WithApiHeaderFn[*geckohttp.RateLimitedClient](demoApiHeader(apiKey)),
			geckohttp.WithRateLimit[*geckohttp.RateLimitedClient](reqPerMinute),
			geckohttp.WithRetryPolicy[*geckohttp.RateLimitedClient](5, 2*time.Second)),
		BaseURL,
	)
}

// NewProApiClient creates a new Client configured for the Pro API with the provided API key and HTTP client
func NewProApiClient(apiKey string, c *http.Client) *Client {
	return newClient(
		geckohttp.NewClient(
			geckohttp.WithHttpClient[*geckohttp.Client](c),
			geckohttp.WithApiHeaderFn[*geckohttp.Client](proApiHeader(apiKey)),
		),
		ProBaseURL,
	)
}

// NewProApiRateLimitedClient creates a new Client configured for the Pro API with rate limiting.
// It takes an API key, HTTP client, and rate limiting configuration parameters:
//   - reqPerMinute: Maximum number of requests allowed per minute, which depends on the paid plan
//   - maxRetries: Maximum number of retry attempts for failed requests
//   - baseDelay: Initial delay between retries, which will be exponentially increased
func NewProApiRateLimitedClient(apiKey string, c *http.Client, reqPerMinute, maxRetries int, baseDelay time.Duration) *Client {
	return newClient(
		geckohttp.NewRateLimitedClient(
			geckohttp.WithHttpClient[*geckohttp.RateLimitedClient](c),
			geckohttp.WithApiHeaderFn[*geckohttp.RateLimitedClient](proApiHeader(apiKey)),
			geckohttp.WithRateLimit[*geckohttp.RateLimitedClient](reqPerMinute),
			geckohttp.WithRetryPolicy[*geckohttp.RateLimitedClient](maxRetries, baseDelay),
		),
		ProBaseURL,
	)
}

// newClient creates a new Client with the provided HTTP client and base URL
func newClient(c geckohttp.HttpClient, url string) *Client {
	return &Client{
		PingClient:           ping.NewClient(c, url),
		KeyClient:            key.NewClient(c, url),
		SimpleClient:         simple.NewClient(c, url),
		CoinsClient:          coins.NewClient(c, url),
		ContractClient:       contract.NewClient(c, url),
		AssetPlatformsClient: assetPlatforms.NewClient(c, url),
		CategoriesClient:     categories.NewClient(c, url),
		PublicTreasuryClient: publicTreasury.NewClient(c, url),
		ExchangesClient:      exchanges.NewClient(c, url),
		DerivativesClient:    derivatives.NewClient(c, url),
		NftsClient:           nfts.NewClient(c, url),
		ExchangeRatesClient:  exchangeRates.NewClient(c, url),
		SearchClient:         search.NewClient(c, url),
		TrendingClient:       trending.NewClient(c, url),
		GlobalClient:         global.NewClient(c, url),
		TokenListsClient:     tokenLists.NewClient(c, url),
		OnchainClient:        onchain.NewClient(c, url),
	}
}
