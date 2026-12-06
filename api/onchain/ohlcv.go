package onchain

import (
	"context"
	"fmt"
	"net/url"

	"github.com/JulianToledano/goingecko/v3/api/internal"
	"github.com/JulianToledano/goingecko/v3/api/onchain/types"
)

// OHLCV chart timeframes.
const (
	TimeframeDay    = "day"
	TimeframeHour   = "hour"
	TimeframeMinute = "minute"
	TimeframeSecond = "second"
)

// poolOHLCVOption is an interface that extends internal.Option to provide options specific to the
// pool OHLCV chart endpoint.
type poolOHLCVOption interface {
	internal.Option

	IsOnchainPoolOHLCVOption()
}

// tokenOHLCVOption is an interface that extends internal.Option to provide options specific to the
// token OHLCV chart endpoint.
type tokenOHLCVOption interface {
	internal.Option

	IsOnchainTokenOHLCVOption()
}

// ohlcvOption is accepted by both OHLCV chart endpoints.
type ohlcvOption struct{ internal.Option }

func (ohlcvOption) IsOnchainPoolOHLCVOption()  {}
func (ohlcvOption) IsOnchainTokenOHLCVOption() {}

// WithAggregate returns an option that sets the time period aggregated in each candle.
// Valid values: "1" for day, "1", "4", "12" for hour, "1", "5", "15" for minute and
// "1", "15", "30" for second. Default: "1".
func WithAggregate(aggregate string) ohlcvOption {
	return ohlcvOption{stringValue{"aggregate", aggregate}}
}

// WithBeforeTimestamp returns an option that returns candles up to and including the one that
// contains timestamp (unix seconds).
func WithBeforeTimestamp(timestamp int64) ohlcvOption {
	return ohlcvOption{intValue{"before_timestamp", timestamp}}
}

// WithLimit returns an option that sets the number of candles to return. Maximum: 1000. Default: 100.
func WithLimit(limit int) ohlcvOption {
	return ohlcvOption{intValue{"limit", int64(limit)}}
}

// WithCurrency returns an option that returns the candles in "usd" or in the quote "token".
// Default: "usd".
func WithCurrency(currency string) ohlcvOption {
	return ohlcvOption{stringValue{"currency", currency}}
}

// WithIncludeEmptyIntervals returns an option that includes empty intervals with no trades.
// Default: false.
func WithIncludeEmptyIntervals(include bool) ohlcvOption {
	return ohlcvOption{boolValue{"include_empty_intervals", include}}
}

// OnchainPoolOHLCV allows you to query the OHLCV chart of a pool by network and pool address.
// timeframe is one of TimeframeDay, TimeframeHour, TimeframeMinute or TimeframeSecond.
//
//	👍 Tips
//
//	    Combine timeframe with WithAggregate for custom intervals, e.g. minute and "15" for 15 minute candles.
//	    Use WithToken("quote") to invert the chart.
//
//	📘 Notes
//
//	    Each call returns at most a 6 month range, use WithBeforeTimestamp to page back.
func (c *OnchainClient) OnchainPoolOHLCV(ctx context.Context, network, poolAddress, timeframe string, options ...poolOHLCVOption) (*types.OHLCVResponse, error) {
	params := url.Values{}
	applyOptions(params, options)

	return get[types.OHLCVResponse](ctx, c, fmt.Sprintf("/networks/%s/pools/%s/ohlcv/%s", network, poolAddress, timeframe), params)
}

// OnchainTokenOHLCV allows you to query the OHLCV chart of a token by network and token address,
// aggregated from the token's most liquid pool.
// timeframe is one of TimeframeDay, TimeframeHour, TimeframeMinute or TimeframeSecond.
//
//	💼 Exclusive for Paid Plan subscribers (Analyst/Lite/Pro/Enterprise).
//
//	📘 Notes
//
//	    Each call returns at most a 6 month range, use WithBeforeTimestamp to page back.
func (c *OnchainClient) OnchainTokenOHLCV(ctx context.Context, network, tokenAddress, timeframe string, options ...tokenOHLCVOption) (*types.OHLCVResponse, error) {
	params := url.Values{}
	applyOptions(params, options)

	return get[types.OHLCVResponse](ctx, c, fmt.Sprintf("/networks/%s/tokens/%s/ohlcv/%s", network, tokenAddress, timeframe), params)
}
