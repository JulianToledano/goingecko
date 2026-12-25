package coins

import (
	"context"
	"net/url"

	"github.com/JulianToledano/goingecko/v3/api/coins/types"
	"github.com/JulianToledano/goingecko/v3/api/internal"
)

// IdCirculatingSupplyChartOption is an interface that extends internal.Option to provide
// specific options for the CoinsIdCirculatingSupplyChart endpoint.
type IdCirculatingSupplyChartOption interface {
	internal.Option
	IsIdCirculatingSupplyChartOption()
}

// WithIntervalIdCirculatingSupplyChart sets the interval between data points in the response.
// Valid values: 5m, hourly, daily.
func WithIntervalIdCirculatingSupplyChart(interval string) IdCirculatingSupplyChartOption {
	return intervalIdCirculatingSupplyChartOption{interval: interval}
}

// CoinsIdCirculatingSupplyChart allows you to query historical circulating supply of a coin by number of days from now.
//
// This is an Enterprise API endpoint.
func (c *CoinsClient) CoinsIdCirculatingSupplyChart(ctx context.Context, id, days string, options ...IdCirculatingSupplyChartOption) (*types.SupplyChart, error) {
	params := url.Values{}
	params.Add("days", days)

	for _, opt := range options {
		opt.Apply(&params)
	}

	return internal.Get[types.SupplyChart](ctx, c, c.coinsUrl(), params, "/%s/circulating_supply_chart", id)
}

type intervalIdCirculatingSupplyChartOption struct {
	interval string
}

func (o intervalIdCirculatingSupplyChartOption) Apply(v *url.Values) {
	v.Set("interval", o.interval)
}

func (intervalIdCirculatingSupplyChartOption) IsIdCirculatingSupplyChartOption() {}
