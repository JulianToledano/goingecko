package tokenLists

import (
	"context"
	"encoding/json"

	"github.com/JulianToledano/goingecko/v3/api/internal"
	"github.com/JulianToledano/goingecko/v3/api/tokenLists/types"
)

// TokenListsAll allows you to query all tokens for an asset platform supported by the Ethereum token list standard.
func (c *TokenListsClient) TokenListsAll(ctx context.Context, assetPlatformID string) (*types.TokenList, error) {
	path, err := internal.Path("/%s/all.json", assetPlatformID)
	if err != nil {
		return nil, err
	}

	rUrl := c.tokenListsUrl() + path
	resp, err := c.MakeReq(ctx, rUrl)
	if err != nil {
		return nil, err
	}

	var data *types.TokenList
	err = json.Unmarshal(resp, &data)
	if err != nil {
		return nil, err
	}
	return data, nil
}
