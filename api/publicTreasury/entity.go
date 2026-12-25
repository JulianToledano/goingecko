package publicTreasury

import (
	"context"
	"net/url"

	"github.com/JulianToledano/goingecko/v3/api/internal"
	"github.com/JulianToledano/goingecko/v3/api/publicTreasury/types"
)

// EntityOption is an interface that extends internal.Option to provide options specific to the public treasury entity endpoint.
type EntityOption interface {
	internal.Option

	IsEntityOption()
}

// WithHoldingAmountChange returns an EntityOption that includes holding amount changes for the specified comma-separated timeframes.
func WithHoldingAmountChange(holdingAmountChange string) EntityOption {
	return holdingAmountChangeOption{holdingAmountChange}
}

// WithHoldingChangePercentage returns an EntityOption that includes holding change percentages for the specified comma-separated timeframes.
func WithHoldingChangePercentage(holdingChangePercentage string) EntityOption {
	return holdingChangePercentageOption{holdingChangePercentage}
}

// PublicTreasuryEntity allows you to query public companies' or governments' cryptocurrency holdings by entity ID.
func (c *PublicTreasuryClient) PublicTreasuryEntity(ctx context.Context, entityID string, options ...EntityOption) (*types.EntityTreasury, error) {
	params := url.Values{}
	for _, opt := range options {
		opt.Apply(&params)
	}

	return internal.Get[types.EntityTreasury](ctx, c, c.URL, params, "/public_treasury/%s", entityID)
}

type holdingAmountChangeOption struct{ holdingAmountChange string }

func (o holdingAmountChangeOption) Apply(v *url.Values) {
	v.Set("holding_amount_change", o.holdingAmountChange)
}

func (o holdingAmountChangeOption) IsEntityOption() {}

type holdingChangePercentageOption struct{ holdingChangePercentage string }

func (o holdingChangePercentageOption) Apply(v *url.Values) {
	v.Set("holding_change_percentage", o.holdingChangePercentage)
}

func (o holdingChangePercentageOption) IsEntityOption() {}
