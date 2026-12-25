package nfts

import (
	"context"

	"github.com/JulianToledano/goingecko/v3/api/internal"
	"github.com/JulianToledano/goingecko/v3/api/nfts/types"
)

// NftsId allows you to query all the NFT data (name, floor price, 24 hr volume....) based on the nft collection id.
//
//	📘 Notes
//
//	    Cache / Update Frequency: every 60 seconds for all the API plans
func (c *NftsClient) NftsId(ctx context.Context, id string) (*types.NftId, error) {
	return internal.Get[types.NftId](ctx, c, c.nftsUrl(), nil, "/%s", id)
}
