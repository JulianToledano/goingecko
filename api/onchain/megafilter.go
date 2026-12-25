package onchain

import (
	"context"
	"net/url"

	"github.com/JulianToledano/goingecko/v3/api/internal"
	"github.com/JulianToledano/goingecko/v3/api/onchain/types"
)

// MegafilterOption is an interface that extends internal.Option to provide options specific to the
// pools megafilter endpoint.
type MegafilterOption interface {
	internal.Option

	IsOnchainMegafilterOption()
}

type megafilterParam struct{ internal.Option }

func (megafilterParam) IsOnchainMegafilterOption() {}

// WithNetworks returns a MegafilterOption that filters pools by network ids.
func WithNetworks(networks ...string) MegafilterOption {
	return megafilterParam{listValue{"networks", networks}}
}

// WithDexes returns a MegafilterOption that filters pools by DEX ids.
func WithDexes(dexes ...string) MegafilterOption {
	return megafilterParam{listValue{"dexes", dexes}}
}

// WithQuoteTokenAddresses returns a MegafilterOption that filters pools whose quote token is one of
// addresses. Maximum: 50 addresses.
func WithQuoteTokenAddresses(addresses ...string) MegafilterOption {
	return megafilterParam{listValue{"quote_token_addresses", addresses}}
}

// WithQuoteTokenPreset returns a MegafilterOption that filters pools whose quote token belongs to a
// preset group. Valid values: "rwa_stock".
func WithQuoteTokenPreset(preset string) MegafilterOption {
	return megafilterParam{stringValue{"quote_token_preset", preset}}
}

// WithFdvUsdMin returns a MegafilterOption that sets the minimum fully diluted value in USD.
func WithFdvUsdMin(fdv float64) MegafilterOption {
	return megafilterParam{floatValue{"fdv_usd_min", fdv}}
}

// WithFdvUsdMax returns a MegafilterOption that sets the maximum fully diluted value in USD.
func WithFdvUsdMax(fdv float64) MegafilterOption {
	return megafilterParam{floatValue{"fdv_usd_max", fdv}}
}

// WithReserveInUsdMax returns a MegafilterOption that sets the maximum reserve in USD.
func WithReserveInUsdMax(reserve float64) MegafilterOption {
	return megafilterParam{floatValue{"reserve_in_usd_max", reserve}}
}

// WithH24VolumeUsdMin returns a MegafilterOption that sets the minimum 24hr volume in USD.
func WithH24VolumeUsdMin(volume float64) MegafilterOption {
	return megafilterParam{floatValue{"h24_volume_usd_min", volume}}
}

// WithH24VolumeUsdMax returns a MegafilterOption that sets the maximum 24hr volume in USD.
func WithH24VolumeUsdMax(volume float64) MegafilterOption {
	return megafilterParam{floatValue{"h24_volume_usd_max", volume}}
}

// WithPoolCreatedHourMin returns a MegafilterOption that sets the minimum pool age in hours.
func WithPoolCreatedHourMin(hours float64) MegafilterOption {
	return megafilterParam{floatValue{"pool_created_hour_min", hours}}
}

// WithPoolCreatedHourMax returns a MegafilterOption that sets the maximum pool age in hours.
func WithPoolCreatedHourMax(hours float64) MegafilterOption {
	return megafilterParam{floatValue{"pool_created_hour_max", hours}}
}

// WithTxCountMin returns a MegafilterOption that sets the minimum transaction count.
func WithTxCountMin(count int) MegafilterOption {
	return megafilterParam{intValue{"tx_count_min", int64(count)}}
}

// WithTxCountMax returns a MegafilterOption that sets the maximum transaction count.
func WithTxCountMax(count int) MegafilterOption {
	return megafilterParam{intValue{"tx_count_max", int64(count)}}
}

// WithTxCountDuration returns a MegafilterOption that sets the duration of the transaction count filters.
// Valid values: "5m", "1h", "6h", "24h". Default: "24h".
func WithTxCountDuration(duration string) MegafilterOption {
	return megafilterParam{stringValue{"tx_count_duration", duration}}
}

// WithBuysMin returns a MegafilterOption that sets the minimum number of buy transactions.
func WithBuysMin(buys int) MegafilterOption {
	return megafilterParam{intValue{"buys_min", int64(buys)}}
}

// WithBuysMax returns a MegafilterOption that sets the maximum number of buy transactions.
func WithBuysMax(buys int) MegafilterOption {
	return megafilterParam{intValue{"buys_max", int64(buys)}}
}

// WithBuysDuration returns a MegafilterOption that sets the duration of the buy transactions filters.
// Valid values: "5m", "1h", "6h", "24h". Default: "24h".
func WithBuysDuration(duration string) MegafilterOption {
	return megafilterParam{stringValue{"buys_duration", duration}}
}

// WithSellsMin returns a MegafilterOption that sets the minimum number of sell transactions.
func WithSellsMin(sells int) MegafilterOption {
	return megafilterParam{intValue{"sells_min", int64(sells)}}
}

// WithSellsMax returns a MegafilterOption that sets the maximum number of sell transactions.
func WithSellsMax(sells int) MegafilterOption {
	return megafilterParam{intValue{"sells_max", int64(sells)}}
}

// WithSellsDuration returns a MegafilterOption that sets the duration of the sell transactions filters.
// Valid values: "5m", "1h", "6h", "24h". Default: "24h".
func WithSellsDuration(duration string) MegafilterOption {
	return megafilterParam{stringValue{"sells_duration", duration}}
}

// WithPriceChangePercentageMin returns a MegafilterOption that sets the minimum price change percentage.
func WithPriceChangePercentageMin(percentage float64) MegafilterOption {
	return megafilterParam{floatValue{"price_change_percentage_min", percentage}}
}

// WithPriceChangePercentageMax returns a MegafilterOption that sets the maximum price change percentage.
func WithPriceChangePercentageMax(percentage float64) MegafilterOption {
	return megafilterParam{floatValue{"price_change_percentage_max", percentage}}
}

// WithPriceChangePercentageDuration returns a MegafilterOption that sets the duration of the price
// change percentage filters. Valid values: "5m", "1h", "6h", "24h". Default: "24h".
func WithPriceChangePercentageDuration(duration string) MegafilterOption {
	return megafilterParam{stringValue{"price_change_percentage_duration", duration}}
}

// WithBuyTaxPercentageMin returns a MegafilterOption that sets the minimum buy tax percentage.
func WithBuyTaxPercentageMin(percentage float64) MegafilterOption {
	return megafilterParam{floatValue{"buy_tax_percentage_min", percentage}}
}

// WithBuyTaxPercentageMax returns a MegafilterOption that sets the maximum buy tax percentage.
func WithBuyTaxPercentageMax(percentage float64) MegafilterOption {
	return megafilterParam{floatValue{"buy_tax_percentage_max", percentage}}
}

// WithSellTaxPercentageMin returns a MegafilterOption that sets the minimum sell tax percentage.
func WithSellTaxPercentageMin(percentage float64) MegafilterOption {
	return megafilterParam{floatValue{"sell_tax_percentage_min", percentage}}
}

// WithSellTaxPercentageMax returns a MegafilterOption that sets the maximum sell tax percentage.
func WithSellTaxPercentageMax(percentage float64) MegafilterOption {
	return megafilterParam{floatValue{"sell_tax_percentage_max", percentage}}
}

// WithHolderCountMin returns a MegafilterOption that sets the minimum holder count.
func WithHolderCountMin(count int) MegafilterOption {
	return megafilterParam{intValue{"holder_count_min", int64(count)}}
}

// WithHolderCountMax returns a MegafilterOption that sets the maximum holder count.
func WithHolderCountMax(count int) MegafilterOption {
	return megafilterParam{intValue{"holder_count_max", int64(count)}}
}

// WithTop10HoldersPercentageMin returns a MegafilterOption that sets the minimum percentage held by the
// top 10 holders.
func WithTop10HoldersPercentageMin(percentage float64) MegafilterOption {
	return megafilterParam{floatValue{"top_10_holders_percentage_min", percentage}}
}

// WithTop10HoldersPercentageMax returns a MegafilterOption that sets the maximum percentage held by the
// top 10 holders.
func WithTop10HoldersPercentageMax(percentage float64) MegafilterOption {
	return megafilterParam{floatValue{"top_10_holders_percentage_max", percentage}}
}

// WithChecks returns a MegafilterOption that only returns pools passing the checks.
// Valid values: "no_honeypot", "good_gt_score", "on_coingecko", "has_social".
func WithChecks(checks ...string) MegafilterOption {
	return megafilterParam{listValue{"checks", checks}}
}

// WithIncludeUnknownHoneypotTokens returns a MegafilterOption that also includes tokens with an unknown
// honeypot status when the "no_honeypot" check is set. Default: false.
func WithIncludeUnknownHoneypotTokens(include bool) MegafilterOption {
	return megafilterParam{boolValue{"include_unknown_honeypot_tokens", include}}
}

// OnchainPoolsMegafilter allows you to query pools across all networks with a wide range of filters
// such as networks, DEXes, FDV, reserve, volume, pool age, transactions, taxes, holders and checks.
//
//	💼 Exclusive for Paid Plan subscribers (Analyst/Lite/Pro/Enterprise).
//
//	👍 Tips
//
//	    Sort with WithSort, e.g. "h6_trending" (default), "h24_volume_usd_desc" or "pool_created_at_desc".
func (c *OnchainClient) OnchainPoolsMegafilter(ctx context.Context, options ...MegafilterOption) (*types.PoolsResponse, error) {
	params := url.Values{}
	applyOptions(params, options)

	return get[types.PoolsResponse](ctx, c, params, "/pools/megafilter")
}
