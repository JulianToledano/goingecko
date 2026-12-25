package tokenLists

import (
	"context"

	"github.com/JulianToledano/goingecko/v3/api/internal"
	"github.com/JulianToledano/goingecko/v3/api/tokenLists/types"
)

// TokenListsAll allows you to query all tokens for an asset platform supported by the Ethereum token list standard.
func (c *TokenListsClient) TokenListsAll(ctx context.Context, assetPlatformID string) (*types.TokenList, error) {
	return internal.Get[types.TokenList](ctx, c, c.tokenListsUrl(), nil, "/%s/all.json", assetPlatformID)
}
