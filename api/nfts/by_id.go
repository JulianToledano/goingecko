package nfts

import (
	"context"
	"encoding/json"

	"github.com/JulianToledano/goingecko/v3/api/internal"
	"github.com/JulianToledano/goingecko/v3/api/nfts/types"
)

// NftsId allows you to query all the NFT data (name, floor price, 24 hr volume....) based on the nft collection id.
//
//	📘 Notes
//
//	    Cache / Update Frequency: every 60 seconds for all the API plans
func (c *NftsClient) NftsId(ctx context.Context, id string) (*types.NftId, error) {
	path, err := internal.Path("/%s", id)
	if err != nil {
		return nil, err
	}

	rUrl := c.nftsUrl() + path
	resp, err := c.MakeReq(ctx, rUrl)
	if err != nil {
		return nil, err
	}

	var data *types.NftId
	err = json.Unmarshal(resp, &data)
	if err != nil {
		return nil, err
	}

	return data, nil
}
