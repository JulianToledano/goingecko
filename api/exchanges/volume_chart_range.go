package exchanges

import (
	"context"
	"net/url"

	"github.com/JulianToledano/goingecko/v3/api/exchanges/types"
	"github.com/JulianToledano/goingecko/v3/api/internal"
)

// ExchangesIdVolumeChartRange allows you to query historical volume chart data in BTC by date range based on an exchange ID.
//
// This is a Pro API endpoint.
func (c *ExchangesClient) ExchangesIdVolumeChartRange(ctx context.Context, id, from, to string) ([]types.Volume, error) {
	params := url.Values{}
	params.Add("from", from)
	params.Add("to", to)

	return internal.GetValue[[]types.Volume](ctx, c, c.exchangesUrl(), params, "/%s/volume_chart/range", id)
}
