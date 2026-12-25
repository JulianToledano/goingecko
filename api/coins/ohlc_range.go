package coins

import (
	"context"
	"net/url"

	"github.com/JulianToledano/goingecko/v3/api/coins/types"
	"github.com/JulianToledano/goingecko/v3/api/internal"
)

// CoinsOhlcRange allows you to get the OHLC chart (Open, High, Low, Close) of a coin within a range of timestamps.
//
// This is a Pro API endpoint.
func (c *CoinsClient) CoinsOhlcRange(ctx context.Context, id, vsCurrency, from, to, interval string) (*types.Ohlc, error) {
	params := url.Values{}
	params.Add("vs_currency", vsCurrency)
	params.Add("from", from)
	params.Add("to", to)
	params.Add("interval", interval)

	return internal.Get[types.Ohlc](ctx, c, c.coinsUrl(), params, "/%s/ohlc/range", id)
}
