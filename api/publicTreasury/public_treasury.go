package publicTreasury

import (
	"context"
	"net/url"
	"strconv"

	"github.com/JulianToledano/goingecko/v3/api/internal"
	"github.com/JulianToledano/goingecko/v3/api/publicTreasury/types"
)

// PublicTreasuryCoinIdOption is an interface that extends internal.Option to provide options specific to the public treasury coin ID endpoint.
type PublicTreasuryCoinIdOption interface {
	internal.Option

	IsPublicTreasuryCoinIdOption()
}

// WithPublicTreasuryPerPage returns a PublicTreasuryCoinIdOption that sets the number of treasury holdings returned per page.
func WithPublicTreasuryPerPage(perPage int) PublicTreasuryCoinIdOption {
	return publicTreasuryPerPageOption{perPage}
}

// WithPublicTreasuryPage returns a PublicTreasuryCoinIdOption that sets the page of treasury holdings to return.
func WithPublicTreasuryPage(page int) PublicTreasuryCoinIdOption {
	return publicTreasuryPageOption{page}
}

// WithPublicTreasuryOrder returns a PublicTreasuryCoinIdOption that sets the sort order for treasury holdings.
// Supported values are "total_holdings_usd_desc" and "total_holdings_usd_asc".
func WithPublicTreasuryOrder(order string) PublicTreasuryCoinIdOption {
	return publicTreasuryOrderOption{order}
}

// PublicTreasuryCoinId allows you to query public companies' cryptocurrency holdings by coin ID.
func (c *PublicTreasuryClient) PublicTreasuryCoinId(ctx context.Context, id string, options ...PublicTreasuryCoinIdOption) (*types.Treasury, error) {
	return c.PublicTreasuryCoinIdByEntity(ctx, "companies", id, options...)
}

// PublicTreasuryCoinIdByEntity allows you to query public companies' or governments' cryptocurrency holdings by coin ID.
// Supported entity values are "companies" and "governments".
func (c *PublicTreasuryClient) PublicTreasuryCoinIdByEntity(ctx context.Context, entity, coinID string, options ...PublicTreasuryCoinIdOption) (*types.Treasury, error) {
	params := url.Values{}
	for _, opt := range options {
		opt.Apply(&params)
	}

	return internal.Get[types.Treasury](ctx, c, c.URL, params, "/%s/public_treasury/%s", entity, coinID)
}

type publicTreasuryPerPageOption struct{ perPage int }

func (o publicTreasuryPerPageOption) Apply(v *url.Values) {
	v.Set("per_page", strconv.Itoa(o.perPage))
}

func (o publicTreasuryPerPageOption) IsPublicTreasuryCoinIdOption() {}

type publicTreasuryPageOption struct{ page int }

func (o publicTreasuryPageOption) Apply(v *url.Values) {
	v.Set("page", strconv.Itoa(o.page))
}

func (o publicTreasuryPageOption) IsPublicTreasuryCoinIdOption() {}

type publicTreasuryOrderOption struct{ order string }

func (o publicTreasuryOrderOption) Apply(v *url.Values) {
	v.Set("order", o.order)
}

func (o publicTreasuryOrderOption) IsPublicTreasuryCoinIdOption() {}
