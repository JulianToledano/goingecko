package onchain

import (
	"context"
	"net/url"

	"github.com/JulianToledano/goingecko/v3/api/internal"
	"github.com/JulianToledano/goingecko/v3/api/onchain/types"
)

// searchPoolsOption is an interface that extends internal.Option to provide options specific to the
// search pools endpoint.
type searchPoolsOption interface {
	internal.Option

	IsOnchainSearchPoolsOption()
}

// OnchainSearchPools allows you to search pools across all networks by pool address, token name,
// token symbol or token contract address.
//
//	📘 Notes
//
//	    Returns up to 20 pools per page, paging beyond 10 pages requires a paid plan.
//	    Unverified token market caps are returned as null.
func (c *OnchainClient) OnchainSearchPools(ctx context.Context, query string, options ...searchPoolsOption) (*types.PoolsResponse, error) {
	params := url.Values{}
	if query != "" {
		params.Set("query", query)
	}
	applyOptions(params, options)

	return get[types.PoolsResponse](ctx, c, "/search/pools", params)
}
