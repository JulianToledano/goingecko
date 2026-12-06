package onchain

import (
	"net/url"
	"strconv"
)

// Query param values. They only implement internal.Option, the endpoint marker
// methods are added by the option types that wrap them.
type (
	stringValue struct{ key, value string }
	intValue    struct {
		key   string
		value int64
	}
	floatValue struct {
		key   string
		value float64
	}
	boolValue struct {
		key   string
		value bool
	}
	listValue struct {
		key    string
		values []string
	}
	timeRangeValue struct{ from, to string }
)

func (o stringValue) Apply(v *url.Values) { v.Set(o.key, o.value) }
func (o intValue) Apply(v *url.Values)    { v.Set(o.key, strconv.FormatInt(o.value, 10)) }
func (o floatValue) Apply(v *url.Values) {
	v.Set(o.key, strconv.FormatFloat(o.value, 'f', -1, 64))
}
func (o boolValue) Apply(v *url.Values) { v.Set(o.key, strconv.FormatBool(o.value)) }
func (o listValue) Apply(v *url.Values) { v.Set(o.key, joinList(o.values)) }
func (o timeRangeValue) Apply(v *url.Values) {
	v.Set("from", o.from)
	v.Set("to", o.to)
}

// The options below are shared by several endpoints. Each one implements the marker
// method of every endpoint that accepts it, so passing it to an endpoint that does not
// support the param is a compile time error.

// WithInclude returns an option that requests related resources under the top level `included` key.
// Available values depend on the endpoint, e.g. "base_token", "quote_token", "dex", "network",
// "top_pools" or "pool".
func WithInclude(include ...string) includeOption {
	return includeOption{listValue{"include", include}}
}

type includeOption struct{ listValue }

func (includeOption) IsOnchainSearchPoolsOption()           {}
func (includeOption) IsOnchainPoolOption()                  {}
func (includeOption) IsOnchainPoolInfoOption()              {}
func (includeOption) IsOnchainPoolsListOption()             {}
func (includeOption) IsOnchainTokenPoolsOption()            {}
func (includeOption) IsOnchainMegafilterOption()            {}
func (includeOption) IsOnchainNewPoolsOption()              {}
func (includeOption) IsOnchainTrendingPoolsOption()         {}
func (includeOption) IsOnchainTrendingSearchPoolsOption()   {}
func (includeOption) IsOnchainTokenOption()                 {}
func (includeOption) IsOnchainRecentlyUpdatedTokensOption() {}
func (includeOption) IsOnchainCategoryPoolsOption()         {}

// WithPage returns an option that selects the page of results to return. Default: 1.
func WithPage(page int) pageOption {
	return pageOption{intValue{"page", int64(page)}}
}

type pageOption struct{ intValue }

func (pageOption) IsOnchainSearchPoolsOption()    {}
func (pageOption) IsOnchainNetworksOption()       {}
func (pageOption) IsOnchainPoolsListOption()      {}
func (pageOption) IsOnchainTokenPoolsOption()     {}
func (pageOption) IsOnchainMegafilterOption()     {}
func (pageOption) IsOnchainNewPoolsOption()       {}
func (pageOption) IsOnchainTrendingPoolsOption()  {}
func (pageOption) IsOnchainWalletBalancesOption() {}
func (pageOption) IsOnchainWalletPnlOption()      {}
func (pageOption) IsOnchainCategoriesOption()     {}
func (pageOption) IsOnchainCategoryPoolsOption()  {}

// WithPerPage returns an option that sets the number of results per page.
func WithPerPage(perPage int) perPageOption {
	return perPageOption{intValue{"per_page", int64(perPage)}}
}

type perPageOption struct{ intValue }

func (perPageOption) IsOnchainPoolTradesOption()       {}
func (perPageOption) IsOnchainPoolTradesRangeOption()  {}
func (perPageOption) IsOnchainLiquidityEventsOption()  {}
func (perPageOption) IsOnchainTokenTradesOption()      {}
func (perPageOption) IsOnchainTokenTradesRangeOption() {}
func (perPageOption) IsOnchainWalletBalancesOption()   {}
func (perPageOption) IsOnchainWalletTransfersOption()  {}
func (perPageOption) IsOnchainWalletTradesOption()     {}
func (perPageOption) IsOnchainWalletPnlOption()        {}

// WithCursor returns an option that fetches the page after the one that returned cursor.
// Pass the `meta.next_cursor` value of the previous response unchanged.
func WithCursor(cursor string) cursorOption {
	return cursorOption{stringValue{"cursor", cursor}}
}

type cursorOption struct{ stringValue }

func (cursorOption) IsOnchainPoolTradesOption()       {}
func (cursorOption) IsOnchainPoolTradesRangeOption()  {}
func (cursorOption) IsOnchainLiquidityEventsOption()  {}
func (cursorOption) IsOnchainTokenTradesOption()      {}
func (cursorOption) IsOnchainTokenTradesRangeOption() {}
func (cursorOption) IsOnchainWalletTransfersOption()  {}
func (cursorOption) IsOnchainWalletTradesOption()     {}

// WithSort returns an option that sorts the results by field. Available values depend on the
// endpoint, e.g. "h24_volume_usd_desc" for pools or "realized_pnl_usd_desc" for traders.
func WithSort(sort string) sortOption {
	return sortOption{stringValue{"sort", sort}}
}

type sortOption struct{ stringValue }

func (sortOption) IsOnchainPoolsListOption()      {}
func (sortOption) IsOnchainTokenPoolsOption()     {}
func (sortOption) IsOnchainMegafilterOption()     {}
func (sortOption) IsOnchainTopTradersOption()     {}
func (sortOption) IsOnchainWalletBalancesOption() {}
func (sortOption) IsOnchainWalletPnlOption()      {}
func (sortOption) IsOnchainCategoriesOption()     {}
func (sortOption) IsOnchainCategoryPoolsOption()  {}

// WithNetwork returns an option that filters the results by network id.
func WithNetwork(network string) networkOption {
	return networkOption{stringValue{"network", network}}
}

type networkOption struct{ stringValue }

func (networkOption) IsOnchainSearchPoolsOption()           {}
func (networkOption) IsOnchainRecentlyUpdatedTokensOption() {}

// WithIncludeGTCommunityData returns an option that includes GeckoTerminal community data
// (sentiment votes and suspicious reports). Default: false.
func WithIncludeGTCommunityData(include bool) includeGTCommunityDataOption {
	return includeGTCommunityDataOption{boolValue{"include_gt_community_data", include}}
}

type includeGTCommunityDataOption struct{ boolValue }

func (includeGTCommunityDataOption) IsOnchainPoolsListOption()     {}
func (includeGTCommunityDataOption) IsOnchainTokenPoolsOption()    {}
func (includeGTCommunityDataOption) IsOnchainNewPoolsOption()      {}
func (includeGTCommunityDataOption) IsOnchainTrendingPoolsOption() {}

// WithIncludeInactiveSource returns an option that includes data from inactive pools using
// their most recent swap. Default: false.
func WithIncludeInactiveSource(include bool) includeInactiveSourceOption {
	return includeInactiveSourceOption{boolValue{"include_inactive_source", include}}
}

type includeInactiveSourceOption struct{ boolValue }

func (includeInactiveSourceOption) IsOnchainTokenPriceOption() {}
func (includeInactiveSourceOption) IsOnchainTokenPoolsOption() {}
func (includeInactiveSourceOption) IsOnchainTokenOption()      {}
func (includeInactiveSourceOption) IsOnchainTokenOHLCVOption() {}

// WithIncludeComposition returns an option that includes the balance and liquidity value of
// the base and quote tokens of the pools. Default: false.
func WithIncludeComposition(include bool) includeCompositionOption {
	return includeCompositionOption{boolValue{"include_composition", include}}
}

type includeCompositionOption struct{ boolValue }

func (includeCompositionOption) IsOnchainPoolOption()  {}
func (includeCompositionOption) IsOnchainTokenOption() {}

// WithToken returns an option that sets the `token` param. On pool OHLCV and pool trades it
// selects the token to return data for ("base", "quote" or a token address), which can be used to
// invert the chart. On wallet transfers and trades it filters the results by token address.
func WithToken(token string) tokenParamOption {
	return tokenParamOption{stringValue{"token", token}}
}

type tokenParamOption struct{ stringValue }

func (tokenParamOption) IsOnchainPoolOHLCVOption()       {}
func (tokenParamOption) IsOnchainPoolTradesOption()      {}
func (tokenParamOption) IsOnchainPoolTradesRangeOption() {}
func (tokenParamOption) IsOnchainWalletTransfersOption() {}
func (tokenParamOption) IsOnchainWalletTradesOption()    {}

// WithIncludeAnomalous returns an option that includes trades flagged as anomalous. Default: false.
func WithIncludeAnomalous(include bool) includeAnomalousOption {
	return includeAnomalousOption{boolValue{"include_anomalous", include}}
}

type includeAnomalousOption struct{ boolValue }

func (includeAnomalousOption) IsOnchainPoolTradesOption()       {}
func (includeAnomalousOption) IsOnchainPoolTradesRangeOption()  {}
func (includeAnomalousOption) IsOnchainTokenTradesOption()      {}
func (includeAnomalousOption) IsOnchainTokenTradesRangeOption() {}
func (includeAnomalousOption) IsOnchainWalletTradesOption()     {}

// WithTradeVolumeInUsdGreaterThan returns an option that only returns trades with a volume in USD
// greater than volume. Default: 0.
func WithTradeVolumeInUsdGreaterThan(volume float64) tradeVolumeOption {
	return tradeVolumeOption{floatValue{"trade_volume_in_usd_greater_than", volume}}
}

type tradeVolumeOption struct{ floatValue }

func (tradeVolumeOption) IsOnchainPoolTradesOption()       {}
func (tradeVolumeOption) IsOnchainPoolTradesRangeOption()  {}
func (tradeVolumeOption) IsOnchainTokenTradesOption()      {}
func (tradeVolumeOption) IsOnchainTokenTradesRangeOption() {}

// WithTradingPeriod returns an option that sets the lookback period of the trades.
// Valid values: "1d", "7d", "30d". Default: "1d".
func WithTradingPeriod(period string) tradingPeriodOption {
	return tradingPeriodOption{stringValue{"trading_period", period}}
}

type tradingPeriodOption struct{ stringValue }

func (tradingPeriodOption) IsOnchainPoolTradesOption()  {}
func (tradingPeriodOption) IsOnchainTokenTradesOption() {}

// WithTimeRange returns an option that only returns results between from and to. Both accept an
// ISO date string (`YYYY-MM-DD` or `YYYY-MM-DDTHH:MM`) or a UNIX timestamp.
func WithTimeRange(from, to string) timeRangeOption {
	return timeRangeOption{timeRangeValue{from, to}}
}

type timeRangeOption struct{ timeRangeValue }

func (timeRangeOption) IsOnchainWalletTransfersOption() {}
func (timeRangeOption) IsOnchainWalletTradesOption()    {}

// WithReserveInUsdMin returns an option that sets the minimum reserve in USD. On the wallet
// balances endpoint it applies to the total reserve of each holding's token.
func WithReserveInUsdMin(reserve float64) reserveInUsdMinOption {
	return reserveInUsdMinOption{floatValue{"reserve_in_usd_min", reserve}}
}

type reserveInUsdMinOption struct{ floatValue }

func (reserveInUsdMinOption) IsOnchainMegafilterOption()     {}
func (reserveInUsdMinOption) IsOnchainWalletBalancesOption() {}
