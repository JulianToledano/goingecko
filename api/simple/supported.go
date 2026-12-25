package simple

import (
	"context"

	"github.com/JulianToledano/goingecko/v3/api/internal"
	"github.com/JulianToledano/goingecko/v3/api/simple/types"
)

// SimpleSupportedVsCurrency allows you to query all the supported currencies on CoinGecko.
//
//	👍 Tips
//
//	    You may use this endpoint to query the list of currencies for other endpoints that contain params like vs_currencies
//
//	📘Notes
//
//	    Cache/Update Frequency: every 30 seconds for Pro API (Analyst, Lite, Pro, Enterprise)
func (c *SimpleClient) SimpleSupportedVsCurrency(ctx context.Context) (*types.SupportedVsCurrency, error) {
	return internal.Get[types.SupportedVsCurrency](ctx, c, c.simpleUrl(), nil, "/supported_vs_currencies")
}
