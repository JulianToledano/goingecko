package coins

import (
	"context"

	"github.com/JulianToledano/goingecko/v3/api/coins/types"
	"github.com/JulianToledano/goingecko/v3/api/internal"
)

// CoinsListNew allows you to query the latest 200 coins recently listed on CoinGecko.
//
// This is a Pro API endpoint.
func (c *CoinsClient) CoinsListNew(ctx context.Context) ([]*types.RecentlyAddedCoin, error) {
	return internal.GetValue[[]*types.RecentlyAddedCoin](ctx, c, c.coinsUrl(), nil, "/list/new")
}
