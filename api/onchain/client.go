package onchain

import (
	"context"
	"net/url"
	"strings"

	"github.com/JulianToledano/goingecko/v3/api/internal"
	geckohttp "github.com/JulianToledano/goingecko/v3/http"
)

// OnchainClient queries the onchain DEX API endpoints, powered by GeckoTerminal.
type OnchainClient struct {
	*internal.Client
}

func NewClient(c geckohttp.HttpClient, baseURL string) *OnchainClient {
	return &OnchainClient{
		internal.NewClient(c, baseURL),
	}
}

// get requests an onchain endpoint and decodes its JSON response into T.
// The path is built with internal.Path from pathFormat and segments.
func get[T any](ctx context.Context, c *OnchainClient, params url.Values, pathFormat string, segments ...string) (*T, error) {
	return internal.Get[T](ctx, c, c.URL+"/onchain", params, pathFormat, segments...)
}

// applyOptions applies the options to params.
func applyOptions[O internal.Option](params url.Values, options []O) {
	for _, opt := range options {
		opt.Apply(&params)
	}
}

// joinList joins addresses or ids into the comma separated list the API expects.
func joinList(values []string) string {
	return strings.Join(values, ",")
}
