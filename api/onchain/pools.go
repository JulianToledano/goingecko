package onchain

import (
	"context"
	"fmt"
	"net/url"

	"github.com/JulianToledano/goingecko/v3/api/internal"
	"github.com/JulianToledano/goingecko/v3/api/onchain/types"
)

// poolOption is an interface that extends internal.Option to provide options specific to the
// specific and multiple pools data endpoints.
type poolOption interface {
	internal.Option

	IsOnchainPoolOption()
}

type poolParam struct{ internal.Option }

func (poolParam) IsOnchainPoolOption() {}

// WithIncludeVolumeBreakdown returns a poolOption that includes the buy, sell and net buy volume
// breakdown. Default: false.
func WithIncludeVolumeBreakdown(include bool) poolOption {
	return poolParam{boolValue{"include_volume_breakdown", include}}
}

// poolInfoOption is an interface that extends internal.Option to provide options specific to the
// pool tokens info endpoint.
type poolInfoOption interface {
	internal.Option

	IsOnchainPoolInfoOption()
}

// poolsListOption is an interface that extends internal.Option to provide options specific to the
// top pools by network and top pools by DEX endpoints.
type poolsListOption interface {
	internal.Option

	IsOnchainPoolsListOption()
}

// tokenPoolsOption is an interface that extends internal.Option to provide options specific to the
// top pools by token address endpoint.
type tokenPoolsOption interface {
	internal.Option

	IsOnchainTokenPoolsOption()
}

// OnchainPool allows you to query a specific pool by network and pool address.
//
//	📘 Notes
//
//	    Unverified token market caps are returned as null.
//	    locked_liquidity_percentage is updated daily.
//	    Bonding curve pools (e.g. non-graduated launchpad pools) return launchpad_details.
func (c *OnchainClient) OnchainPool(ctx context.Context, network, address string, options ...poolOption) (*types.PoolResponse, error) {
	params := url.Values{}
	applyOptions(params, options)

	return get[types.PoolResponse](ctx, c, fmt.Sprintf("/networks/%s/pools/%s", network, address), params)
}

// OnchainPoolsMulti allows you to query multiple pools by network and pool addresses.
//
//	📘 Notes
//
//	    Addresses not found in GeckoTerminal are ignored.
func (c *OnchainClient) OnchainPoolsMulti(ctx context.Context, network string, addresses []string, options ...poolOption) (*types.PoolsResponse, error) {
	params := url.Values{}
	applyOptions(params, options)

	return get[types.PoolsResponse](ctx, c, fmt.Sprintf("/networks/%s/pools/multi/%s", network, joinList(addresses)), params)
}

// OnchainPoolInfo allows you to query the metadata (token details, socials, scores, etc.) of the tokens
// of a pool by network and pool address. Use WithInclude("pool") to include the pool.
func (c *OnchainClient) OnchainPoolInfo(ctx context.Context, network, poolAddress string, options ...poolInfoOption) (*types.PoolInfoResponse, error) {
	params := url.Values{}
	applyOptions(params, options)

	return get[types.PoolInfoResponse](ctx, c, fmt.Sprintf("/networks/%s/pools/%s/info", network, poolAddress), params)
}

// OnchainNetworkPools allows you to query the top pools on a network.
//
//	👍 Tips
//
//	    Sort with WithSort("h24_tx_count_desc") (default) or WithSort("h24_volume_usd_desc").
func (c *OnchainClient) OnchainNetworkPools(ctx context.Context, network string, options ...poolsListOption) (*types.PoolsResponse, error) {
	params := url.Values{}
	applyOptions(params, options)

	return get[types.PoolsResponse](ctx, c, fmt.Sprintf("/networks/%s/pools", network), params)
}

// OnchainDexPools allows you to query the top pools of a DEX on a network.
//
//	👍 Tips
//
//	    Sort with WithSort("h24_tx_count_desc") (default) or WithSort("h24_volume_usd_desc").
func (c *OnchainClient) OnchainDexPools(ctx context.Context, network, dex string, options ...poolsListOption) (*types.PoolsResponse, error) {
	params := url.Values{}
	applyOptions(params, options)

	return get[types.PoolsResponse](ctx, c, fmt.Sprintf("/networks/%s/dexes/%s/pools", network, dex), params)
}

// OnchainTokenPools allows you to query the top pools of a token by network and token contract address.
//
//	👍 Tips
//
//	    Sort with WithSort("h24_volume_usd_liquidity_desc") (default), WithSort("h24_tx_count_desc")
//	    or WithSort("h24_volume_usd_desc").
func (c *OnchainClient) OnchainTokenPools(ctx context.Context, network, tokenAddress string, options ...tokenPoolsOption) (*types.PoolsResponse, error) {
	params := url.Values{}
	applyOptions(params, options)

	return get[types.PoolsResponse](ctx, c, fmt.Sprintf("/networks/%s/tokens/%s/pools", network, tokenAddress), params)
}
