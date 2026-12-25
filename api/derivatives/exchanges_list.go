package derivatives

import (
	"context"

	"github.com/JulianToledano/goingecko/v3/api/derivatives/types"
	"github.com/JulianToledano/goingecko/v3/api/internal"
)

// DerivativesExchangesList allows you to query all the derivatives exchanges with id and name on CoinGecko.
//
//	👍 Tips
//
//	    You may use this endpoint to query the list of exchanges for other endpoints that contain params like id (derivatives exchange's id)
//
//	📘 Notes
//
//	    Cache / Update Frequency: every 5 minutes for all the API plans
func (c *DerivativesClient) DerivativesExchangesList(ctx context.Context) ([]types.DerivativesListItem, error) {
	return internal.GetValue[[]types.DerivativesListItem](ctx, c, c.derivativesUrl(), nil, "/exchanges/list")
}
