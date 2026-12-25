package global

import (
	"context"
	"net/url"

	"github.com/JulianToledano/goingecko/v3/api/global/types"
	"github.com/JulianToledano/goingecko/v3/api/internal"
)

// MarketCapChartOption is an interface that extends internal.Option to provide
// specific options for the GlobalMarketCapChart endpoint.
type MarketCapChartOption interface {
	internal.Option
	IsMarketCapChartOption()
}

// WithGlobalMarketCapChartVsCurrency sets the target currency for market cap and volume values.
func WithGlobalMarketCapChartVsCurrency(vsCurrency string) MarketCapChartOption {
	return vsCurrencyMarketCapChartOption{vsCurrency: vsCurrency}
}

// GlobalMarketCapChart allows you to query historical global market cap and volume data by number of days from now.
//
// This is a Pro API endpoint.
func (c *GlobalClient) GlobalMarketCapChart(ctx context.Context, days string, options ...MarketCapChartOption) (*types.MarketCapChart, error) {
	params := url.Values{}
	params.Add("days", days)

	for _, opt := range options {
		opt.Apply(&params)
	}

	return internal.Get[types.MarketCapChart](ctx, c, c.globalUrl(), params, "/market_cap_chart")
}

type vsCurrencyMarketCapChartOption struct {
	vsCurrency string
}

func (o vsCurrencyMarketCapChartOption) Apply(v *url.Values) {
	v.Set("vs_currency", o.vsCurrency)
}

func (vsCurrencyMarketCapChartOption) IsMarketCapChartOption() {}
