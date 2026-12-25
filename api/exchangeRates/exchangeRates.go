package exchangeRates

import (
	"context"

	"github.com/JulianToledano/goingecko/v3/api/exchangeRates/types"
	"github.com/JulianToledano/goingecko/v3/api/internal"
)

// ExchangeRates allows you to query BTC exchange rates with other currencies.
//
//	👍 Tips
//
//	    You may use this endpoint to convert the response data, which is originally in BTC, to other currencies
//
//	📘Notes
//
//	    Cache / Update Frequency: every 5 minutes for all the API plans
func (c *ExchangeRatesClient) ExchangeRates(ctx context.Context) (*types.Rates, error) {
	return internal.Get[types.Rates](ctx, c, c.exchangeRatesUrl(), nil, "")
}
