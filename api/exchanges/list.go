package exchanges

import (
	"context"
	"net/url"

	"github.com/JulianToledano/goingecko/v3/api/exchanges/types"
	"github.com/JulianToledano/goingecko/v3/api/internal"
)

// ListOption is an interface that extends internal.Option to provide options specific to the exchanges list endpoint.
type ListOption interface {
	internal.Option

	IsListOption()
}

// WithStatus returns a ListOption that filters exchanges by their status.
// The status parameter can be used to filter exchanges based on their current operational status.
func WithStatus(status string) ListOption {
	return statusOption{status}
}

// ExchangesList allows you to query all the supported exchanges with exchanges’ data (id, name, country, .... etc) that have active trading volumes on CoinGecko.
//
//	👍 Tips
//
//	    You may include values such as per_page and page to specify how many results you would like to show in the responses per page and which page of responses you would like to show.
//
//	📘 Notes
//
//	    All the exchanges in the responses are the exchanges with active trading volume on CoinGecko, any inactive or deactivated exchanges will be removed from the list
//	    Cache / Update Frequency: every 60 seconds for all the API plans
func (c *ExchangesClient) ExchangesList(ctx context.Context, options ...ListOption) ([]types.ExchangeId, error) {
	params := url.Values{}
	for _, opt := range options {
		opt.Apply(&params)
	}

	return internal.GetValue[[]types.ExchangeId](ctx, c, c.exchangesUrl(), params, "/list")
}

type statusOption struct{ status string }

func (o statusOption) Apply(v *url.Values) {
	v.Set("status", o.status)
}

func (o statusOption) IsListOption() {}
