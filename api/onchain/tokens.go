package onchain

import (
	"context"
	"fmt"
	"net/url"

	"github.com/JulianToledano/goingecko/v3/api/internal"
	"github.com/JulianToledano/goingecko/v3/api/onchain/types"
)

// tokenOption is an interface that extends internal.Option to provide options specific to the
// token data endpoints.
type tokenOption interface {
	internal.Option

	IsOnchainTokenOption()
}

// recentlyUpdatedTokensOption is an interface that extends internal.Option to provide options specific
// to the most recently updated tokens endpoint.
type recentlyUpdatedTokensOption interface {
	internal.Option

	IsOnchainRecentlyUpdatedTokensOption()
}

// OnchainToken allows you to query a token's market data by network and token contract address.
//
//	👍 Tips
//
//	    Use WithInclude("top_pools") to return the top pools of the token under Included.
//
//	📘 Notes
//
//	    Unverified token market caps are returned as null.
func (c *OnchainClient) OnchainToken(ctx context.Context, network, address string, options ...tokenOption) (*types.TokenResponse, error) {
	params := url.Values{}
	applyOptions(params, options)

	return get[types.TokenResponse](ctx, c, fmt.Sprintf("/networks/%s/tokens/%s", network, address), params)
}

// OnchainTokensMulti allows you to query the market data of multiple tokens by network and token
// contract addresses.
//
//	📘 Notes
//
//	    Addresses not found in GeckoTerminal are ignored.
func (c *OnchainClient) OnchainTokensMulti(ctx context.Context, network string, addresses []string, options ...tokenOption) (*types.TokensResponse, error) {
	params := url.Values{}
	applyOptions(params, options)

	return get[types.TokensResponse](ctx, c, fmt.Sprintf("/networks/%s/tokens/multi/%s", network, joinList(addresses)), params)
}

// OnchainTokensAcrossNetworks allows you to query the market data of multiple tokens across networks in
// a single request. Each token is a `network_id:token_address` pair, up to 50 pairs per request.
//
//	👑 Exclusive for Enterprise Plan subscribers.
func (c *OnchainClient) OnchainTokensAcrossNetworks(ctx context.Context, tokens []string, options ...tokenOption) (*types.TokensResponse, error) {
	params := url.Values{}
	params.Set("tokens", joinList(tokens))
	applyOptions(params, options)

	return get[types.TokensResponse](ctx, c, "/tokens/multi", params)
}

// OnchainTokenInfo allows you to query a token's metadata (name, symbol, CoinGecko id, socials, scores,
// holders, etc.) by network and token contract address.
func (c *OnchainClient) OnchainTokenInfo(ctx context.Context, network, address string) (*types.TokenInfoResponse, error) {
	return get[types.TokenInfoResponse](ctx, c, fmt.Sprintf("/networks/%s/tokens/%s/info", network, address), url.Values{})
}

// OnchainTokensInfoRecentlyUpdated allows you to query the 100 most recently updated tokens info across
// all networks.
//
//	👍 Tips
//
//	    Use WithNetwork to filter by network and WithInclude("network") to include the networks.
func (c *OnchainClient) OnchainTokensInfoRecentlyUpdated(ctx context.Context, options ...recentlyUpdatedTokensOption) (*types.RecentlyUpdatedTokensResponse, error) {
	params := url.Values{}
	applyOptions(params, options)

	return get[types.RecentlyUpdatedTokensResponse](ctx, c, "/tokens/info_recently_updated", params)
}
