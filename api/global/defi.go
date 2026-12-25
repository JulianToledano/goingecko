package global

import (
	"context"

	"github.com/JulianToledano/goingecko/v3/api/global/types"
	"github.com/JulianToledano/goingecko/v3/api/internal"
)

// DecentralizedFinanceDEFI allows you query top 100 cryptocurrency global decentralized finance (defi) data including defi market cap, trading volume.
//
//	📘Notes
//
//	    Cache / Update Frequency: every 60 minutes for all the API plans
func (c *GlobalClient) DecentralizedFinanceDEFI(ctx context.Context) (*types.Defi, error) {
	return internal.Get[types.Defi](ctx, c, c.globalUrl(), nil, "/decentralized_finance_defi")
}
