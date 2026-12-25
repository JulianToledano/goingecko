package onchain

import (
	"context"
	"net/url"

	"github.com/JulianToledano/goingecko/v3/api/internal"
	"github.com/JulianToledano/goingecko/v3/api/onchain/types"
)

// PoolTradesOption is an interface that extends internal.Option to provide options specific to the
// trades by pool address endpoint.
type PoolTradesOption interface {
	internal.Option

	IsOnchainPoolTradesOption()
}

// PoolTradesRangeOption is an interface that extends internal.Option to provide options specific to the
// trades within time range by pool address endpoint.
type PoolTradesRangeOption interface {
	internal.Option

	IsOnchainPoolTradesRangeOption()
}

// LiquidityEventsOption is an interface that extends internal.Option to provide options specific to the
// liquidity events by pool address endpoint.
type LiquidityEventsOption interface {
	internal.Option

	IsOnchainLiquidityEventsOption()
}

type liquidityEventsParam struct{ internal.Option }

func (liquidityEventsParam) IsOnchainLiquidityEventsOption() {}

// WithKind returns a LiquidityEventsOption that filters liquidity events by kind.
// Valid values: "add", "remove". Omit it to return both.
func WithKind(kind string) LiquidityEventsOption {
	return liquidityEventsParam{stringValue{"kind", kind}}
}

// WithVolumeInUsdGreaterThan returns a LiquidityEventsOption that only returns liquidity events with a
// volume in USD greater than volume. Must be a positive number.
func WithVolumeInUsdGreaterThan(volume float64) LiquidityEventsOption {
	return liquidityEventsParam{floatValue{"volume_in_usd_greater_than", volume}}
}

// TokenTradesOption is an interface that extends internal.Option to provide options specific to the
// trades by token address endpoint.
type TokenTradesOption interface {
	internal.Option

	IsOnchainTokenTradesOption()
}

// TokenTradesRangeOption is an interface that extends internal.Option to provide options specific to the
// trades within time range by token address endpoint.
type TokenTradesRangeOption interface {
	internal.Option

	IsOnchainTokenTradesRangeOption()
}

// TopTradersOption is an interface that extends internal.Option to provide options specific to the
// top token traders endpoint.
type TopTradersOption interface {
	internal.Option

	IsOnchainTopTradersOption()
}

type topTradersParam struct{ internal.Option }

func (topTradersParam) IsOnchainTopTradersOption() {}

// WithTraders returns a TopTradersOption that sets the number of top traders to return, any integer
// or "max". Default: "10".
func WithTraders(traders string) TopTradersOption {
	return topTradersParam{stringValue{"traders", traders}}
}

// WithIncludeAddressLabel returns a TopTradersOption that includes the address label data of the
// traders. Default: false.
func WithIncludeAddressLabel(include bool) TopTradersOption {
	return topTradersParam{boolValue{"include_address_label", include}}
}

// OnchainPoolTrades allows you to query the trades of a pool by network and pool address.
//
//	📘 Notes
//
//	    Paginate by passing Meta.NextCursor to WithCursor, it is nil on the last page.
//	    WithTradingPeriod, WithCursor and WithPerPage require a paid plan (Analyst and above),
//	    without them the endpoint returns the last 300 trades from the past 24 hours.
func (c *OnchainClient) OnchainPoolTrades(ctx context.Context, network, poolAddress string, options ...PoolTradesOption) (*types.TradesResponse, error) {
	params := url.Values{}
	applyOptions(params, options)

	return get[types.TradesResponse](ctx, c, params, "/networks/%s/pools/%s/trades", network, poolAddress)
}

// OnchainPoolTradesRange allows you to query the trades of a pool between from and to. Both accept an
// ISO date string (`YYYY-MM-DD` or `YYYY-MM-DDTHH:MM`) or a UNIX timestamp.
//
//	💼 Exclusive for Paid Plan subscribers (Analyst/Lite/Pro/Enterprise).
//
//	📘 Notes
//
//	    Both ends are inclusive and the window cannot exceed 30 days.
//	    Paginate by passing Meta.NextCursor to WithCursor, it is nil on the last page.
func (c *OnchainClient) OnchainPoolTradesRange(ctx context.Context, network, poolAddress, from, to string, options ...PoolTradesRangeOption) (*types.TradesResponse, error) {
	params := url.Values{}
	params.Set("from", from)
	params.Set("to", to)
	applyOptions(params, options)

	return get[types.TradesResponse](ctx, c, params, "/networks/%s/pools/%s/trades/range", network, poolAddress)
}

// OnchainPoolLiquidityEvents allows you to query the add and remove liquidity events of a pool by
// network and pool address.
//
//	💼 Exclusive for Paid Plan subscribers (Analyst/Lite/Pro/Enterprise).
//
//	📘 Notes
//
//	    Paginate by passing Meta.NextCursor to WithCursor, it is nil on the last page.
//	    Only some networks and DEXes are supported, other pools return a 400.
func (c *OnchainClient) OnchainPoolLiquidityEvents(ctx context.Context, network, poolAddress string, options ...LiquidityEventsOption) (*types.LiquidityEventsResponse, error) {
	params := url.Values{}
	applyOptions(params, options)

	return get[types.LiquidityEventsResponse](ctx, c, params, "/networks/%s/pools/%s/liquidity_events", network, poolAddress)
}

// OnchainTokenTrades allows you to query the trades across all pools of a token by network and token
// address.
//
//	💼 Exclusive for Paid Plan subscribers (Analyst/Lite/Pro/Enterprise).
//
//	📘 Notes
//
//	    Paginate by passing Meta.NextCursor to WithCursor, it is nil on the last page.
func (c *OnchainClient) OnchainTokenTrades(ctx context.Context, network, tokenAddress string, options ...TokenTradesOption) (*types.TradesResponse, error) {
	params := url.Values{}
	applyOptions(params, options)

	return get[types.TradesResponse](ctx, c, params, "/networks/%s/tokens/%s/trades", network, tokenAddress)
}

// OnchainTokenTradesRange allows you to query the trades across all pools of a token between from and
// to. Both accept an ISO date string (`YYYY-MM-DD` or `YYYY-MM-DDTHH:MM`) or a UNIX timestamp.
//
//	💼 Exclusive for Paid Plan subscribers (Analyst/Lite/Pro/Enterprise).
//
//	📘 Notes
//
//	    Both ends are inclusive and the window cannot exceed 30 days.
//	    Paginate by passing Meta.NextCursor to WithCursor, it is nil on the last page.
func (c *OnchainClient) OnchainTokenTradesRange(ctx context.Context, network, tokenAddress, from, to string, options ...TokenTradesRangeOption) (*types.TradesResponse, error) {
	params := url.Values{}
	params.Set("from", from)
	params.Set("to", to)
	applyOptions(params, options)

	return get[types.TradesResponse](ctx, c, params, "/networks/%s/tokens/%s/trades/range", network, tokenAddress)
}

// OnchainTokenTopTraders allows you to query the top traders of a token by network and token address.
//
//	💼 Exclusive for Paid Plan subscribers (Analyst/Lite/Pro/Enterprise).
//
//	📘 Notes
//
//	    This data is in beta. Only tokens created after 1 September 2023 are supported, stablecoins
//	    and wrapped native tokens are not.
func (c *OnchainClient) OnchainTokenTopTraders(ctx context.Context, network, tokenAddress string, options ...TopTradersOption) (*types.TopTradersResponse, error) {
	params := url.Values{}
	applyOptions(params, options)

	return get[types.TopTradersResponse](ctx, c, params, "/networks/%s/tokens/%s/top_traders", network, tokenAddress)
}
