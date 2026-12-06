package onchain

import (
	"context"
	"fmt"
	"net/url"

	"github.com/JulianToledano/goingecko/v3/api/internal"
	"github.com/JulianToledano/goingecko/v3/api/onchain/types"
)

// newPoolsOption is an interface that extends internal.Option to provide options specific to the
// new pools endpoints.
type newPoolsOption interface {
	internal.Option

	IsOnchainNewPoolsOption()
}

// trendingPoolsOption is an interface that extends internal.Option to provide options specific to the
// trending pools endpoints.
type trendingPoolsOption interface {
	internal.Option

	IsOnchainTrendingPoolsOption()
}

type trendingPoolsParam struct{ internal.Option }

func (trendingPoolsParam) IsOnchainTrendingPoolsOption() {}

// WithDuration returns a trendingPoolsOption that sets the duration the trending list is sorted by.
// Valid values: "5m", "1h", "6h", "24h". Default: "24h".
func WithDuration(duration string) trendingPoolsOption {
	return trendingPoolsParam{stringValue{"duration", duration}}
}

// trendingSearchPoolsOption is an interface that extends internal.Option to provide options specific
// to the trending search pools endpoint.
type trendingSearchPoolsOption interface {
	internal.Option

	IsOnchainTrendingSearchPoolsOption()
}

type trendingSearchPoolsParam struct{ internal.Option }

func (trendingSearchPoolsParam) IsOnchainTrendingSearchPoolsOption() {}

// WithPools returns a trendingSearchPoolsOption that sets the number of pools to return.
// Maximum: 10. Default: 4.
func WithPools(pools int) trendingSearchPoolsOption {
	return trendingSearchPoolsParam{intValue{"pools", int64(pools)}}
}

// OnchainNewPools allows you to query the latest pools across all networks.
func (c *OnchainClient) OnchainNewPools(ctx context.Context, options ...newPoolsOption) (*types.PoolsResponse, error) {
	params := url.Values{}
	applyOptions(params, options)

	return get[types.PoolsResponse](ctx, c, "/networks/new_pools", params)
}

// OnchainNetworkNewPools allows you to query the latest pools on a network.
func (c *OnchainClient) OnchainNetworkNewPools(ctx context.Context, network string, options ...newPoolsOption) (*types.PoolsResponse, error) {
	params := url.Values{}
	applyOptions(params, options)

	return get[types.PoolsResponse](ctx, c, fmt.Sprintf("/networks/%s/new_pools", network), params)
}

// OnchainTrendingPools allows you to query the trending pools across all networks.
func (c *OnchainClient) OnchainTrendingPools(ctx context.Context, options ...trendingPoolsOption) (*types.PoolsResponse, error) {
	params := url.Values{}
	applyOptions(params, options)

	return get[types.PoolsResponse](ctx, c, "/networks/trending_pools", params)
}

// OnchainNetworkTrendingPools allows you to query the trending pools on a network.
func (c *OnchainClient) OnchainNetworkTrendingPools(ctx context.Context, network string, options ...trendingPoolsOption) (*types.PoolsResponse, error) {
	params := url.Values{}
	applyOptions(params, options)

	return get[types.PoolsResponse](ctx, c, fmt.Sprintf("/networks/%s/trending_pools", network), params)
}

// OnchainTrendingSearchPools allows you to query the trending search pools across all networks on
// GeckoTerminal. The rank of each pool is returned in TrendingRank.
//
//	💼 Exclusive for Paid Plan subscribers (Analyst/Lite/Pro/Enterprise).
func (c *OnchainClient) OnchainTrendingSearchPools(ctx context.Context, options ...trendingSearchPoolsOption) (*types.PoolsResponse, error) {
	params := url.Values{}
	applyOptions(params, options)

	return get[types.PoolsResponse](ctx, c, "/pools/trending_search", params)
}
