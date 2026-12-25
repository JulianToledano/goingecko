package nfts

import (
	"context"
	"net/url"

	"github.com/JulianToledano/goingecko/v3/api/internal"
	"github.com/JulianToledano/goingecko/v3/api/nfts/types"
)

// NftsIdMarketChart allows you to query historical market data of an NFT collection by number of days from now.
//
// This is a Pro API endpoint.
func (c *NftsClient) NftsIdMarketChart(ctx context.Context, id, days string) (*types.NftMarketChart, error) {
	params := url.Values{}
	params.Add("days", days)

	return internal.Get[types.NftMarketChart](ctx, c, c.nftsUrl(), params, "/%s/market_chart", id)
}
