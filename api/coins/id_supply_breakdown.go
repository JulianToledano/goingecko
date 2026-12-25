package coins

import (
	"context"

	"github.com/JulianToledano/goingecko/v3/api/coins/types"
	"github.com/JulianToledano/goingecko/v3/api/internal"
)

// CoinsIdSupplyBreakdown allows you to query the supply breakdown of a coin based on a provided coin ID.
//
// This is a Pro API endpoint.
func (c *CoinsClient) CoinsIdSupplyBreakdown(ctx context.Context, id string) (*types.SupplyBreakdown, error) {
	return internal.Get[types.SupplyBreakdown](ctx, c, c.coinsUrl(), nil, "/%s/supply_breakdown", id)
}
