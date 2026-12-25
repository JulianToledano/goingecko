package categories

import (
	"context"
	"net/url"

	"github.com/JulianToledano/goingecko/v3/api/categories/types"
	"github.com/JulianToledano/goingecko/v3/api/internal"
)

// CategoriesOption is an interface that extends internal.Option to provide
// category-specific options
type CategoriesOption interface {
	internal.Option

	IsCategoryOptions()
}

// WithOrderOption returns a CategoriesOption that sets the order parameter
// for category requests. The order parameter can be used to sort categories
// by market cap, volume, etc.
func WithOrderOption(order string) CategoriesOption {
	return &orderOption{order}
}

// Categories allows you to query all the coins categories with market data (market cap, volume, etc.) on CoinGecko.
//
//	📘Notes
//
//	    CoinGecko Equivalent Page: https://www.coingecko.com/en/categories
//	    Cache / Update Frequency: every 5 minutes for all the API plans
//	    CoinGecko categories are different from GeckoTerminal categories
func (c *CategoriesClient) Categories(ctx context.Context, options ...CategoriesOption) (*types.CategoriesWithMarketDataList, error) {
	params := url.Values{}

	for _, opt := range options {
		opt.Apply(&params)
	}

	return internal.Get[types.CategoriesWithMarketDataList](ctx, c, c.categoriesUrl(), params, "")
}

type orderOption struct{ order string }

func (o orderOption) Apply(v *url.Values) {
	v.Set("order", o.order)
}
func (o orderOption) IsCategoryOptions() {}
