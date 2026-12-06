package onchain

import (
	"context"
	"fmt"
	"net/url"

	"github.com/JulianToledano/goingecko/v3/api/internal"
	"github.com/JulianToledano/goingecko/v3/api/onchain/types"
)

// tokenPriceOption is an interface that extends internal.Option to provide options specific to the
// onchain token price endpoints.
type tokenPriceOption interface {
	internal.Option

	IsOnchainTokenPriceOption()
}

type tokenPriceParam struct{ internal.Option }

func (tokenPriceParam) IsOnchainTokenPriceOption() {}

// WithIncludeMarketCap returns a tokenPriceOption that includes the market capitalization. Default: false.
func WithIncludeMarketCap(include bool) tokenPriceOption {
	return tokenPriceParam{boolValue{"include_market_cap", include}}
}

// WithMcapFdvFallback returns a tokenPriceOption that returns the FDV when the market cap is not available.
// Default: false.
func WithMcapFdvFallback(fallback bool) tokenPriceOption {
	return tokenPriceParam{boolValue{"mcap_fdv_fallback", fallback}}
}

// WithInclude24hrVol returns a tokenPriceOption that includes the 24hr volume. Default: false.
func WithInclude24hrVol(include bool) tokenPriceOption {
	return tokenPriceParam{boolValue{"include_24hr_vol", include}}
}

// WithInclude24hrPriceChange returns a tokenPriceOption that includes the 24hr price change. Default: false.
func WithInclude24hrPriceChange(include bool) tokenPriceOption {
	return tokenPriceParam{boolValue{"include_24hr_price_change", include}}
}

// WithIncludeTotalReserveInUsd returns a tokenPriceOption that includes the total reserve in USD. Default: false.
func WithIncludeTotalReserveInUsd(include bool) tokenPriceOption {
	return tokenPriceParam{boolValue{"include_total_reserve_in_usd", include}}
}

// OnchainSimpleTokenPrice allows you to query token prices by token contract addresses on a network.
//
//	📘 Notes
//
//	    Addresses not found in GeckoTerminal are ignored.
//	    Unverified token market caps are returned as null, use WithMcapFdvFallback to return the FDV instead.
//	    The price is taken from the best pool according to its liquidity and activity.
func (c *OnchainClient) OnchainSimpleTokenPrice(ctx context.Context, network string, addresses []string, options ...tokenPriceOption) (*types.TokenPriceResponse, error) {
	params := url.Values{}
	applyOptions(params, options)

	return get[types.TokenPriceResponse](ctx, c, fmt.Sprintf("/simple/networks/%s/token_price/%s", network, joinList(addresses)), params)
}

// OnchainSimpleTokenPriceAcrossNetworks allows you to query token prices across networks in a single request.
// Each token is a `network_id:token_address` pair, up to 50 pairs per request.
//
//	👑 Exclusive for Enterprise Plan subscribers.
//
//	📘 Notes
//
//	    An unsupported network id fails the whole request, unknown token addresses are omitted.
func (c *OnchainClient) OnchainSimpleTokenPriceAcrossNetworks(ctx context.Context, tokens []string, options ...tokenPriceOption) (*types.TokenPriceResponse, error) {
	params := url.Values{}
	params.Set("tokens", joinList(tokens))
	applyOptions(params, options)

	return get[types.TokenPriceResponse](ctx, c, "/simple/token_price/multi", params)
}
