package derivatives

import (
	"context"

	"github.com/JulianToledano/goingecko/v3/api/derivatives/types"
	"github.com/JulianToledano/goingecko/v3/api/internal"
)

// Derivatives allows you to query all the tickers from derivatives exchanges on CoinGecko.
//
//	📘 Notes
//
//	    Data for open_interest and volume_24h in the endpoint responses are in USD
//	    Cache / Update Frequency: every 30 seconds for all the API plans
func (c *DerivativesClient) Derivatives(ctx context.Context) ([]types.Derivative, error) {
	return internal.GetValue[[]types.Derivative](ctx, c, c.derivativesUrl(), nil, "")
}
