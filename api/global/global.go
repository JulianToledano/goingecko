package global

import (
	"context"

	"github.com/JulianToledano/goingecko/v3/api/global/types"
	"github.com/JulianToledano/goingecko/v3/api/internal"
)

// Global allows you query cryptocurrency global data including active cryptocurrencies, markets, total crypto market cap and etc.
//
//	📘Notes
//
//	    Cache / Update Frequency: every 10 minutes for all the API plans
func (c *GlobalClient) Global(ctx context.Context) (*types.Global, error) {
	return internal.Get[types.Global](ctx, c, c.globalUrl(), nil, "")
}
