package search

import (
	"context"
	"net/url"

	"github.com/JulianToledano/goingecko/v3/api/internal"
	"github.com/JulianToledano/goingecko/v3/api/search/types"
)

// Search allows you to query BTC exchange rates with other currencies.
//
//	👍 Tips
//
//	    You may use this endpoint to convert the response data, which is originally in BTC, to other currencies
//
//	📘Notes
//
//	    Cache / Update Frequency: every 5 minutes for all the API plans
func (c *SearchClient) Search(ctx context.Context, query string) (*types.Search, error) {
	params := url.Values{}
	if query != "" {
		params.Add("query", query)
	}

	return internal.Get[types.Search](ctx, c, c.searchUrl(), params, "")
}
