package onchain

import (
	"context"
	"net/url"

	"github.com/JulianToledano/goingecko/v3/api/internal"
	"github.com/JulianToledano/goingecko/v3/api/onchain/types"
)

// NewPoolsOption is an interface that extends internal.Option to provide options specific to the
// new pools endpoints.
type NewPoolsOption interface {
	internal.Option

	IsOnchainNewPoolsOption()
}

// TrendingPoolsOption is an interface that extends internal.Option to provide options specific to the
// trending pools endpoints.
type TrendingPoolsOption interface {
	internal.Option

	IsOnchainTrendingPoolsOption()
}

type trendingPoolsParam struct{ internal.Option }

func (trendingPoolsParam) IsOnchainTrendingPoolsOption() {}

// WithDuration returns a TrendingPoolsOption that sets the duration the trending list is sorted by.
// Valid values: "5m", "1h", "6h", "24h". Default: "24h".
func WithDuration(duration string) TrendingPoolsOption {
	return trendingPoolsParam{stringValue{"duration", duration}}
}

// TrendingSearchPoolsOption is an interface that extends internal.Option to provide options specific
// to the trending search pools endpoint.
type TrendingSearchPoolsOption interface {
	internal.Option

	IsOnchainTrendingSearchPoolsOption()
}

type trendingSearchPoolsParam struct{ internal.Option }

func (trendingSearchPoolsParam) IsOnchainTrendingSearchPoolsOption() {}

// WithPools returns a TrendingSearchPoolsOption that sets the number of pools to return.
// Maximum: 10. Default: 4.
func WithPools(pools int) TrendingSearchPoolsOption {
	return trendingSearchPoolsParam{intValue{"pools", int64(pools)}}
}

// OnchainNewPools allows you to query the latest pools across all networks.
func (c *OnchainClient) OnchainNewPools(ctx context.Context, options ...NewPoolsOption) (*types.PoolsResponse, error) {
	params := url.Values{}
	applyOptions(params, options)

	return get[types.PoolsResponse](ctx, c, params, "/networks/new_pools")
}

// OnchainNetworkNewPools allows you to query the latest pools on a network.
func (c *OnchainClient) OnchainNetworkNewPools(ctx context.Context, network string, options ...NewPoolsOption) (*types.PoolsResponse, error) {
	params := url.Values{}
	applyOptions(params, options)

	return get[types.PoolsResponse](ctx, c, params, "/networks/%s/new_pools", network)
}

// OnchainTrendingPools allows you to query the trending pools across all networks.
func (c *OnchainClient) OnchainTrendingPools(ctx context.Context, options ...TrendingPoolsOption) (*types.PoolsResponse, error) {
	params := url.Values{}
	applyOptions(params, options)

	return get[types.PoolsResponse](ctx, c, params, "/networks/trending_pools")
}

// OnchainNetworkTrendingPools allows you to query the trending pools on a network.
func (c *OnchainClient) OnchainNetworkTrendingPools(ctx context.Context, network string, options ...TrendingPoolsOption) (*types.PoolsResponse, error) {
	params := url.Values{}
	applyOptions(params, options)

	return get[types.PoolsResponse](ctx, c, params, "/networks/%s/trending_pools", network)
}

// OnchainTrendingSearchPools allows you to query the trending search pools across all networks on
// GeckoTerminal. The rank of each pool is returned in TrendingRank.
//
//	💼 Exclusive for Paid Plan subscribers (Analyst/Lite/Pro/Enterprise).
func (c *OnchainClient) OnchainTrendingSearchPools(ctx context.Context, options ...TrendingSearchPoolsOption) (*types.PoolsResponse, error) {
	params := url.Values{}
	applyOptions(params, options)

	return get[types.PoolsResponse](ctx, c, params, "/pools/trending_search")
}
