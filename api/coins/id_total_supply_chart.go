package coins

import (
	"context"
	"net/url"

	"github.com/JulianToledano/goingecko/v3/api/coins/types"
	"github.com/JulianToledano/goingecko/v3/api/internal"
)

// IdTotalSupplyChartOption is an interface that extends internal.Option to provide
// specific options for the CoinsIdTotalSupplyChart endpoint.
type IdTotalSupplyChartOption interface {
	internal.Option
	IsIdTotalSupplyChartOption()
}

// WithIntervalIdTotalSupplyChart sets the interval between data points in the response.
// Valid value: daily.
func WithIntervalIdTotalSupplyChart(interval string) IdTotalSupplyChartOption {
	return intervalIdTotalSupplyChartOption{interval: interval}
}

// CoinsIdTotalSupplyChart allows you to query historical total supply of a coin by number of days from now.
//
// This is an Enterprise API endpoint.
func (c *CoinsClient) CoinsIdTotalSupplyChart(ctx context.Context, id, days string, options ...IdTotalSupplyChartOption) (*types.SupplyChart, error) {
	params := url.Values{}
	params.Add("days", days)

	for _, opt := range options {
		opt.Apply(&params)
	}

	return internal.Get[types.SupplyChart](ctx, c, c.coinsUrl(), params, "/%s/total_supply_chart", id)
}

type intervalIdTotalSupplyChartOption struct {
	interval string
}

func (o intervalIdTotalSupplyChartOption) Apply(v *url.Values) {
	v.Set("interval", o.interval)
}

func (intervalIdTotalSupplyChartOption) IsIdTotalSupplyChartOption() {}
