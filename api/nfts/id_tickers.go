package nfts

import (
	"context"

	"github.com/JulianToledano/goingecko/v3/api/internal"
	"github.com/JulianToledano/goingecko/v3/api/nfts/types"
)

// NftsIdTickers allows you to query floor price and 24h volume for an NFT collection across NFT marketplaces.
//
// This is a Pro API endpoint.
func (c *NftsClient) NftsIdTickers(ctx context.Context, id string) (*types.NftTickers, error) {
	return internal.Get[types.NftTickers](ctx, c, c.nftsUrl(), nil, "/%s/tickers", id)
}
