package coins

import (
	"context"
	"encoding/json"

	"github.com/JulianToledano/goingecko/v3/api/coins/types"
	"github.com/JulianToledano/goingecko/v3/api/internal"
)

// CoinsIdSupplyBreakdown allows you to query the supply breakdown of a coin based on a provided coin ID.
//
// This is a Pro API endpoint.
func (c *CoinsClient) CoinsIdSupplyBreakdown(ctx context.Context, id string) (*types.SupplyBreakdown, error) {
	path, err := internal.Path("/%s/supply_breakdown", id)
	if err != nil {
		return nil, err
	}

	rUrl := c.coinsUrl() + path
	resp, err := c.MakeReq(ctx, rUrl)
	if err != nil {
		return nil, err
	}

	var data *types.SupplyBreakdown
	err = json.Unmarshal(resp, &data)
	if err != nil {
		return nil, err
	}

	return data, nil
}
