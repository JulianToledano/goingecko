package derivatives

import (
	"context"
	"net/url"
	"strconv"

	"github.com/JulianToledano/goingecko/v3/api/derivatives/types"
	"github.com/JulianToledano/goingecko/v3/api/internal"
)

// ExchangesOption is an interface that extends internal.Option to provide options specific to the derivatives exchanges endpoint.
type ExchangesOption interface {
	internal.Option

	IsExchangesOption()
}

// WithOrderDerivativesExchanges returns an ExchangesOption that sets the ordering of results.
// The order parameter specifies how to sort the derivatives exchanges in the response.
func WithOrderDerivativesExchanges(order string) ExchangesOption {
	return orderExchangeOption{order}
}

// WithPerPageDerivativesExchanges returns an ExchangesOption that sets the number of results per page.
// The perPage parameter specifies how many derivatives exchanges to return per page in the response.
func WithPerPageDerivativesExchanges(perPage int64) ExchangesOption {
	return perPageExchangeOption{perPage}
}

// WithPageDerivativesExchanges returns an ExchangesOption that sets which page of results to return.
// The page parameter specifies which page of derivatives exchanges to return in the response.
func WithPageDerivativesExchanges(page int64) ExchangesOption {
	return pageExchangeOption{page}
}

// DerivativesExchanges allows you to query all the derivatives exchanges with related data (id, name, open interest, .... etc) on CoinGecko.
//
//	👍 Tips
//
//	    You may include values such as per_page and page to specify how many results you would like to show in the responses per page and which page of responses you would like to show
//
//	📘Notes
//
//	    Cache / Update Frequency: every 60 seconds for all the API plans
func (c *DerivativesClient) DerivativesExchanges(ctx context.Context, options ...ExchangesOption) ([]types.Exchange, error) {
	params := url.Values{}
	for _, opt := range options {
		opt.Apply(&params)
	}

	return internal.GetValue[[]types.Exchange](ctx, c, c.derivativesUrl(), params, "/exchanges")
}

type (
	orderExchangeOption   struct{ order string }
	perPageExchangeOption struct{ perPage int64 }
	pageExchangeOption    struct{ page int64 }
)

func (o orderExchangeOption) Apply(v *url.Values) {
	v.Set("order", o.order)
}

func (o perPageExchangeOption) Apply(v *url.Values) {
	v.Set("per_page", strconv.FormatInt(o.perPage, 10))
}

func (o pageExchangeOption) Apply(v *url.Values) {
	v.Set("page", strconv.FormatInt(o.page, 10))
}

func (o orderExchangeOption) IsExchangesOption()   {}
func (o perPageExchangeOption) IsExchangesOption() {}
func (o pageExchangeOption) IsExchangesOption()    {}
