package nfts

import (
	"context"
	"net/url"

	"github.com/JulianToledano/goingecko/v3/api/internal"
	"github.com/JulianToledano/goingecko/v3/api/nfts/types"
)

// NftsContractMarketChart allows you to query historical market data of an NFT collection by contract address.
//
// This is a Pro API endpoint.
func (c *NftsClient) NftsContractMarketChart(ctx context.Context, assetPlatform, contract, days string) (*types.NftMarketChart, error) {
	params := url.Values{}
	params.Add("days", days)

	return internal.Get[types.NftMarketChart](ctx, c, c.nftsUrl(), params, "/%s/contract/%s/market_chart", assetPlatform, contract)
}
