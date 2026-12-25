package onchain

import (
	"context"
	"encoding/json"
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

// onchainUrl builds the URL of an onchain endpoint from its path and query params.
func (c *OnchainClient) onchainUrl(path string, params url.Values) string {
	rUrl := c.URL + "/onchain" + path
	if len(params) > 0 {
		rUrl += "?" + params.Encode()
	}
	return rUrl
}

// get requests an onchain endpoint and decodes its JSON response into T.
// The path is built with internal.Path from pathFormat and segments.
func get[T any](ctx context.Context, c *OnchainClient, params url.Values, pathFormat string, segments ...string) (*T, error) {
	path, err := internal.Path(pathFormat, segments...)
	if err != nil {
		return nil, err
	}

	resp, err := c.MakeReq(ctx, c.onchainUrl(path, params))
	if err != nil {
		return nil, err
	}

	var data T
	err = json.Unmarshal(resp, &data)
	if err != nil {
		return nil, err
	}
	return &data, nil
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
