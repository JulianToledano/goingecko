package coins

import (
	"context"
	"net/url"

	"github.com/JulianToledano/goingecko/v3/api/coins/types"
	"github.com/JulianToledano/goingecko/v3/api/internal"
)

// CoinsIdTotalSupplyChartRange allows you to query historical total supply of a coin within a time range.
//
// This is an Enterprise API endpoint.
func (c *CoinsClient) CoinsIdTotalSupplyChartRange(ctx context.Context, id, from, to string) (*types.SupplyChart, error) {
	params := url.Values{}
	params.Add("from", from)
	params.Add("to", to)

	return internal.Get[types.SupplyChart](ctx, c, c.coinsUrl(), params, "/%s/total_supply_chart/range", id)
}
