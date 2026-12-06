package onchain

import (
	"context"
	"fmt"
	"net/url"

	"github.com/JulianToledano/goingecko/v3/api/internal"
	"github.com/JulianToledano/goingecko/v3/api/onchain/types"
)

// categoriesOption is an interface that extends internal.Option to provide options specific to the
// categories list endpoint.
type categoriesOption interface {
	internal.Option

	IsOnchainCategoriesOption()
}

// categoryPoolsOption is an interface that extends internal.Option to provide options specific to the
// pools by category endpoint.
type categoryPoolsOption interface {
	internal.Option

	IsOnchainCategoryPoolsOption()
}

// OnchainCategories allows you to query all the supported categories on GeckoTerminal. It returns 50
// categories per page. GeckoTerminal categories are different from CoinGecko coin categories.
//
//	💼 Exclusive for Paid Plan subscribers (Analyst/Lite/Pro/Enterprise).
func (c *OnchainClient) OnchainCategories(ctx context.Context, options ...categoriesOption) (*types.CategoriesResponse, error) {
	params := url.Values{}
	applyOptions(params, options)

	return get[types.CategoriesResponse](ctx, c, "/categories", params)
}

// OnchainCategoryPools allows you to query the pools of a GeckoTerminal category. It returns up to 20
// pools per page. Category IDs can be obtained from OnchainCategories.
//
//	💼 Exclusive for Paid Plan subscribers (Analyst/Lite/Pro/Enterprise).
func (c *OnchainClient) OnchainCategoryPools(ctx context.Context, categoryID string, options ...categoryPoolsOption) (*types.PoolsResponse, error) {
	params := url.Values{}
	applyOptions(params, options)

	return get[types.PoolsResponse](ctx, c, fmt.Sprintf("/categories/%s/pools", categoryID), params)
}
