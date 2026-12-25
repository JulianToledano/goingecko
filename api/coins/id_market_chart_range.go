package coins

import (
	"context"
	"net/url"

	"github.com/JulianToledano/goingecko/v3/api/internal"
	"github.com/JulianToledano/goingecko/v3/api/types"
)

// IdMarketChartRangeOption is an interface that extends internal.Option to provide
// specific options for the CoinsIdMarketChartRange endpoint. It includes a marker
// method IsIdMarketChartRangeOption() to ensure type safety for market chart range-specific options.
type IdMarketChartRangeOption interface {
	internal.Option
	IsIdMarketChartRangeOption()
}

// WithIntervalIdMarketChartRange sets the interval between data points in the response.
// Valid values: 5m, hourly, daily
func WithIntervalIdMarketChartRange(interval string) IdMarketChartRangeOption {
	return intervalIdMarketChartRangeOption{interval}
}

// WithPrecisionIdMarketChartRange sets the number of decimal places in the response data.
// Valid values: from 1 to 18
func WithPrecisionIdMarketChartRange(precision string) IdMarketChartRangeOption {
	return precisionIdMarketChartRangeOption{precision}
}

func (c *CoinsClient) CoinsIdMarketChartRange(ctx context.Context, id, currency, from, to string, options ...IdMarketChartRangeOption) (*types.MarketChart, error) {
	params := url.Values{}
	params.Add("vs_currency", currency)
	params.Add("from", from)
	params.Add("to", to)

	for _, opt := range options {
		opt.Apply(&params)
	}

	return internal.Get[types.MarketChart](ctx, c, c.coinsUrl(), params, "/%s/market_chart/range", id)
}

type (
	intervalIdMarketChartRangeOption  struct{ interval string }
	precisionIdMarketChartRangeOption struct{ precision string }
)

func (o intervalIdMarketChartRangeOption) Apply(v *url.Values)  { v.Set("interval", o.interval) }
func (o precisionIdMarketChartRangeOption) Apply(v *url.Values) { v.Set("precision", o.precision) }

func (o intervalIdMarketChartRangeOption) IsIdMarketChartRangeOption()  {}
func (o precisionIdMarketChartRangeOption) IsIdMarketChartRangeOption() {}
