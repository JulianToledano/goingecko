package api

import (
	"fmt"
	"net/url"
)

type dictOption map[string]any

// WithURLParams returns an option that applies the provided key-value pairs as
// URL query parameters. It can be passed to any API method that accepts options.
func WithURLParams(params map[string]any) dictOption {
	return dictOption(params)
}

func (o dictOption) Apply(v *url.Values) {
	for k, value := range o {
		v.Set(k, fmt.Sprintf("%v", value))
	}
}

func (o dictOption) IsAssetPlatformsOption()           {}
func (o dictOption) IsCategoryOptions()                {}
func (o dictOption) IsCoinsIdOption()                  {}
func (o dictOption) IsCoinsIdTickersOption()           {}
func (o dictOption) IsEntitiesListOption()             {}
func (o dictOption) IsEntityOption()                   {}
func (o dictOption) IsExchangesByIdOption()            {}
func (o dictOption) IsExchangesOption()                {}
func (o dictOption) IsExchangesOptions()               {}
func (o dictOption) IsHoldingChartOption()             {}
func (o dictOption) IsIdCirculatingSupplyChartOption() {}
func (o dictOption) IsIdHistoryOption()                {}
func (o dictOption) IsIdMarketChartOption()            {}
func (o dictOption) IsIdMarketChartRangeOption()       {}
func (o dictOption) IsIdTotalSupplyChartOption()       {}
func (o dictOption) IsListOption()                     {}
func (o dictOption) IsMarketCapChartOption()           {}
func (o dictOption) IsMarketChartOption()              {}
func (o dictOption) IsMarketsOption()                  {}
func (o dictOption) IsOhlcOption()                     {}
func (o dictOption) IsPriceOption()                    {}
func (o dictOption) IsPublicTreasuryCoinIdOption()     {}
func (o dictOption) IsTickersOption()                  {}
func (o dictOption) IsTopGainersLosersOption()         {}
func (o dictOption) IsTransactionHistoryOption()       {}

// Onchain DEX API options.

func (o dictOption) IsOnchainCategoriesOption()            {}
func (o dictOption) IsOnchainCategoryPoolsOption()         {}
func (o dictOption) IsOnchainHoldersChartOption()          {}
func (o dictOption) IsOnchainLiquidityEventsOption()       {}
func (o dictOption) IsOnchainMegafilterOption()            {}
func (o dictOption) IsOnchainNetworksOption()              {}
func (o dictOption) IsOnchainNewPoolsOption()              {}
func (o dictOption) IsOnchainPoolInfoOption()              {}
func (o dictOption) IsOnchainPoolOHLCVOption()             {}
func (o dictOption) IsOnchainPoolOption()                  {}
func (o dictOption) IsOnchainPoolTradesOption()            {}
func (o dictOption) IsOnchainPoolTradesRangeOption()       {}
func (o dictOption) IsOnchainPoolsListOption()             {}
func (o dictOption) IsOnchainRecentlyUpdatedTokensOption() {}
func (o dictOption) IsOnchainSearchPoolsOption()           {}
func (o dictOption) IsOnchainTokenOHLCVOption()            {}
func (o dictOption) IsOnchainTokenOption()                 {}
func (o dictOption) IsOnchainTokenPoolsOption()            {}
func (o dictOption) IsOnchainTokenPriceOption()            {}
func (o dictOption) IsOnchainTokenTradesOption()           {}
func (o dictOption) IsOnchainTokenTradesRangeOption()      {}
func (o dictOption) IsOnchainTopHoldersOption()            {}
func (o dictOption) IsOnchainTopTradersOption()            {}
func (o dictOption) IsOnchainTrendingPoolsOption()         {}
func (o dictOption) IsOnchainTrendingSearchPoolsOption()   {}
func (o dictOption) IsOnchainWalletBalancesOption()        {}
func (o dictOption) IsOnchainWalletPnlOption()             {}
func (o dictOption) IsOnchainWalletTradesOption()          {}
func (o dictOption) IsOnchainWalletTransfersOption()       {}
