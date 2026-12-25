package publicTreasury

import (
	"context"
	"net/url"
	"strconv"

	"github.com/JulianToledano/goingecko/v3/api/internal"
	"github.com/JulianToledano/goingecko/v3/api/publicTreasury/types"
)

// HoldingChartOption is an interface that extends internal.Option to provide options specific to the public treasury holding chart endpoint.
type HoldingChartOption interface {
	internal.Option

	IsHoldingChartOption()
}

// WithHoldingChartDays returns a HoldingChartOption that sets the number of days of historical data to include.
func WithHoldingChartDays(days string) HoldingChartOption {
	return holdingChartDaysOption{days}
}

// WithHoldingChartIncludeEmptyIntervals returns a HoldingChartOption that sets whether empty intervals with no transaction data are included.
func WithHoldingChartIncludeEmptyIntervals(includeEmptyIntervals bool) HoldingChartOption {
	return holdingChartIncludeEmptyIntervalsOption{includeEmptyIntervals}
}

// PublicTreasuryHoldingChart allows you to query historical cryptocurrency holdings chart data by entity ID and coin ID.
func (c *PublicTreasuryClient) PublicTreasuryHoldingChart(ctx context.Context, entityID, coinID string, options ...HoldingChartOption) (*types.HoldingChart, error) {
	params := url.Values{}
	for _, opt := range options {
		opt.Apply(&params)
	}

	return internal.Get[types.HoldingChart](ctx, c, c.URL, params, "/public_treasury/%s/%s/holding_chart", entityID, coinID)
}

type holdingChartDaysOption struct{ days string }

func (o holdingChartDaysOption) Apply(v *url.Values) {
	v.Set("days", o.days)
}

func (o holdingChartDaysOption) IsHoldingChartOption() {}

type holdingChartIncludeEmptyIntervalsOption struct{ includeEmptyIntervals bool }

func (o holdingChartIncludeEmptyIntervalsOption) Apply(v *url.Values) {
	v.Set("include_empty_intervals", strconv.FormatBool(o.includeEmptyIntervals))
}

func (o holdingChartIncludeEmptyIntervalsOption) IsHoldingChartOption() {}
