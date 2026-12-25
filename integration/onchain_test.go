//go:build integration

package integration

import (
	"testing"

	"github.com/JulianToledano/goingecko/v3/api/onchain"
)

const (
	weth     = "0xc02aaa39b223fe8d0a0e5c4f27ead9083c756cc2"
	wsol     = "So11111111111111111111111111111111111111112"
	ethPool  = "0x88e6a0c2ddd26feeb64f039a2c41296fcb3f5640"
	ethPool2 = "0x06da0fd433c1a5d7a4faa01111c044910a184553"
	wallet   = "0x9642b23ed1e01df1092b92641051881a322f5d4e"
)

func TestOnchainSimpleTokenPrice(t *testing.T) {
	ctx, rec := record(t)
	got, err := client.OnchainSimpleTokenPrice(ctx,
		"eth",
		[]string{weth, usdc},
		onchain.WithIncludeMarketCap(true),
		onchain.WithMcapFdvFallback(true),
		onchain.WithInclude24hrVol(true),
		onchain.WithInclude24hrPriceChange(true),
		onchain.WithIncludeTotalReserveInUsd(true),
		onchain.WithIncludeInactiveSource(true),
	)
	check(t, rec, got, err, "onchain/simple/networks/eth/token_price/"+weth+","+usdc+
		"?include_market_cap=true&mcap_fdv_fallback=true&include_24hr_vol=true"+
		"&include_24hr_price_change=true&include_total_reserve_in_usd=true&include_inactive_source=true")
}

func TestOnchainSimpleTokenPriceAcrossNetworks(t *testing.T) {
	ctx, rec := record(t)
	got, err := client.OnchainSimpleTokenPriceAcrossNetworks(ctx,
		[]string{"eth:" + weth, "solana:" + wsol},
		onchain.WithIncludeMarketCap(true),
		onchain.WithMcapFdvFallback(true),
		onchain.WithInclude24hrVol(true),
		onchain.WithInclude24hrPriceChange(true),
		onchain.WithIncludeTotalReserveInUsd(true),
		onchain.WithIncludeInactiveSource(true),
	)
	checkPaid(t, rec, got, err, "onchain/simple/token_price/multi?tokens=eth:"+weth+",solana:"+wsol+
		"&include_market_cap=true&mcap_fdv_fallback=true&include_24hr_vol=true"+
		"&include_24hr_price_change=true&include_total_reserve_in_usd=true&include_inactive_source=true")
}

func TestOnchainSearchPools(t *testing.T) {
	ctx, rec := record(t)
	got, err := client.OnchainSearchPools(ctx,
		"weth",
		onchain.WithNetwork("eth"),
		onchain.WithInclude("base_token", "quote_token", "dex"),
		onchain.WithPage(1),
	)
	check(t, rec, got, err, "onchain/search/pools?query=weth&network=eth&page=1&include=base_token,quote_token,dex")
}

func TestOnchainNetworks(t *testing.T) {
	ctx, rec := record(t)
	got, err := client.OnchainNetworks(ctx, onchain.WithPage(1))
	check(t, rec, got, err, "onchain/networks?page=1")
}

func TestOnchainNetworkDexes(t *testing.T) {
	ctx, rec := record(t)
	got, err := client.OnchainNetworkDexes(ctx,
		"eth",
		onchain.WithPage(1),
	)
	check(t, rec, got, err, "onchain/networks/eth/dexes?page=1")
}

func TestOnchainPool(t *testing.T) {
	ctx, rec := record(t)
	got, err := client.OnchainPool(ctx,
		"eth",
		ethPool,
		onchain.WithInclude("base_token", "quote_token", "dex"),
		onchain.WithIncludeVolumeBreakdown(true),
		onchain.WithIncludeComposition(true),
	)
	check(t, rec, got, err, "onchain/networks/eth/pools/"+ethPool+"?include=base_token,quote_token,dex&include_volume_breakdown=true&include_composition=true")
}

func TestOnchainPoolsMulti(t *testing.T) {
	ctx, rec := record(t)
	got, err := client.OnchainPoolsMulti(ctx,
		"eth",
		[]string{ethPool, ethPool2},
		onchain.WithInclude("base_token", "quote_token", "dex"),
		onchain.WithIncludeVolumeBreakdown(true),
		onchain.WithIncludeComposition(true),
	)
	check(t, rec, got, err, "onchain/networks/eth/pools/multi/"+ethPool+","+ethPool2+"?include=base_token,quote_token,dex&include_volume_breakdown=true&include_composition=true")
}

func TestOnchainPoolInfo(t *testing.T) {
	ctx, rec := record(t)
	got, err := client.OnchainPoolInfo(ctx,
		"eth",
		ethPool,
		onchain.WithInclude("pool"),
	)
	check(t, rec, got, err, "onchain/networks/eth/pools/"+ethPool+"/info?include=pool")
}

func TestOnchainNetworkPools(t *testing.T) {
	ctx, rec := record(t)
	got, err := client.OnchainNetworkPools(ctx,
		"eth",
		onchain.WithInclude("base_token", "quote_token", "dex"),
		onchain.WithPage(1),
		onchain.WithSort("h24_volume_usd_desc"),
		onchain.WithIncludeGTCommunityData(true),
	)
	check(t, rec, got, err, "onchain/networks/eth/pools?include=base_token,quote_token,dex&page=1&sort=h24_volume_usd_desc&include_gt_community_data=true")
}

func TestOnchainDexPools(t *testing.T) {
	ctx, rec := record(t)
	got, err := client.OnchainDexPools(ctx,
		"eth",
		"uniswap_v3",
		onchain.WithInclude("base_token", "quote_token", "dex"),
		onchain.WithPage(1),
		onchain.WithSort("h24_volume_usd_desc"),
		onchain.WithIncludeGTCommunityData(true),
	)
	check(t, rec, got, err, "onchain/networks/eth/dexes/uniswap_v3/pools?include=base_token,quote_token,dex&page=1&sort=h24_volume_usd_desc&include_gt_community_data=true")
}

func TestOnchainTokenPools(t *testing.T) {
	ctx, rec := record(t)
	got, err := client.OnchainTokenPools(ctx,
		"eth",
		weth,
		onchain.WithInclude("base_token", "quote_token", "dex"),
		onchain.WithIncludeInactiveSource(true),
		onchain.WithPage(1),
		onchain.WithSort("h24_volume_usd_desc"),
		onchain.WithIncludeGTCommunityData(true),
	)
	check(t, rec, got, err, "onchain/networks/eth/tokens/"+weth+
		"/pools?include=base_token,quote_token,dex&include_inactive_source=true&page=1&sort=h24_volume_usd_desc&include_gt_community_data=true")
}

func TestOnchainPoolsMegafilter(t *testing.T) {
	ctx, rec := record(t)
	got, err := client.OnchainPoolsMegafilter(ctx,
		onchain.WithNetworks("eth", "base"),
		onchain.WithDexes("uniswap_v3"),
		onchain.WithQuoteTokenAddresses(weth),
		onchain.WithQuoteTokenPreset("rwa_stock"),
		onchain.WithInclude("base_token", "quote_token", "dex", "network"),
		onchain.WithPage(1),
		onchain.WithSort("h24_volume_usd_desc"),
		onchain.WithFdvUsdMin(1),
		onchain.WithFdvUsdMax(1000000000000),
		onchain.WithReserveInUsdMin(1),
		onchain.WithReserveInUsdMax(1000000000),
		onchain.WithH24VolumeUsdMin(1),
		onchain.WithH24VolumeUsdMax(1000000000),
		onchain.WithPoolCreatedHourMin(1),
		onchain.WithPoolCreatedHourMax(100000),
		onchain.WithTxCountMin(1),
		onchain.WithTxCountMax(1000000),
		onchain.WithTxCountDuration("24h"),
		onchain.WithBuysMin(1),
		onchain.WithBuysMax(1000000),
		onchain.WithBuysDuration("24h"),
		onchain.WithSellsMin(1),
		onchain.WithSellsMax(1000000),
		onchain.WithSellsDuration("24h"),
		onchain.WithPriceChangePercentageMin(-50),
		onchain.WithPriceChangePercentageMax(50),
		onchain.WithPriceChangePercentageDuration("24h"),
		onchain.WithBuyTaxPercentageMin(0),
		onchain.WithBuyTaxPercentageMax(10),
		onchain.WithSellTaxPercentageMin(0),
		onchain.WithSellTaxPercentageMax(10),
		onchain.WithHolderCountMin(1),
		onchain.WithHolderCountMax(100000000),
		onchain.WithTop10HoldersPercentageMin(0),
		onchain.WithTop10HoldersPercentageMax(100),
		onchain.WithChecks("no_honeypot", "good_gt_score"),
		onchain.WithIncludeUnknownHoneypotTokens(true),
	)
	checkPaid(t, rec, got, err, "onchain/pools/megafilter?quote_token_addresses="+weth+
		"&networks=eth,base&dexes=uniswap_v3&quote_token_preset=rwa_stock&include=base_token,quote_token,dex,network"+
		"&page=1&sort=h24_volume_usd_desc&fdv_usd_min=1&fdv_usd_max=1000000000000"+
		"&reserve_in_usd_min=1&reserve_in_usd_max=1000000000&h24_volume_usd_min=1&h24_volume_usd_max=1000000000"+
		"&pool_created_hour_min=1&pool_created_hour_max=100000&tx_count_min=1&tx_count_max=1000000"+
		"&tx_count_duration=24h&buys_min=1&buys_max=1000000&buys_duration=24h"+
		"&sells_min=1&sells_max=1000000&sells_duration=24h&price_change_percentage_min=-50"+
		"&price_change_percentage_max=50&price_change_percentage_duration=24h&buy_tax_percentage_min=0&buy_tax_percentage_max=10"+
		"&sell_tax_percentage_min=0&sell_tax_percentage_max=10&holder_count_min=1&holder_count_max=100000000"+
		"&top_10_holders_percentage_min=0&top_10_holders_percentage_max=100&checks=no_honeypot,good_gt_score&include_unknown_honeypot_tokens=true")
}

func TestOnchainNewPools(t *testing.T) {
	ctx, rec := record(t)
	got, err := client.OnchainNewPools(ctx,
		onchain.WithInclude("base_token", "quote_token", "dex", "network"),
		onchain.WithPage(1),
		onchain.WithIncludeGTCommunityData(true),
	)
	check(t, rec, got, err, "onchain/networks/new_pools?include=base_token,quote_token,dex,network&page=1&include_gt_community_data=true")
}

func TestOnchainNetworkNewPools(t *testing.T) {
	ctx, rec := record(t)
	got, err := client.OnchainNetworkNewPools(ctx,
		"eth",
		onchain.WithInclude("base_token", "quote_token", "dex"),
		onchain.WithPage(1),
		onchain.WithIncludeGTCommunityData(true),
	)
	check(t, rec, got, err, "onchain/networks/eth/new_pools?include=base_token,quote_token,dex&page=1&include_gt_community_data=true")
}

func TestOnchainTrendingPools(t *testing.T) {
	ctx, rec := record(t)
	got, err := client.OnchainTrendingPools(ctx,
		onchain.WithInclude("base_token", "quote_token", "dex", "network"),
		onchain.WithPage(1),
		onchain.WithDuration("6h"),
		onchain.WithIncludeGTCommunityData(true),
	)
	check(t, rec, got, err, "onchain/networks/trending_pools?include=base_token,quote_token,dex,network&page=1&duration=6h&include_gt_community_data=true")
}

func TestOnchainNetworkTrendingPools(t *testing.T) {
	ctx, rec := record(t)
	got, err := client.OnchainNetworkTrendingPools(ctx,
		"eth",
		onchain.WithInclude("base_token", "quote_token", "dex"),
		onchain.WithPage(1),
		onchain.WithDuration("6h"),
		onchain.WithIncludeGTCommunityData(true),
	)
	check(t, rec, got, err, "onchain/networks/eth/trending_pools?include=base_token,quote_token,dex&page=1&duration=6h&include_gt_community_data=true")
}

func TestOnchainTrendingSearchPools(t *testing.T) {
	ctx, rec := record(t)
	got, err := client.OnchainTrendingSearchPools(ctx,
		onchain.WithInclude("base_token", "quote_token", "dex", "network"),
		onchain.WithPools(10),
	)
	checkPaid(t, rec, got, err, "onchain/pools/trending_search?include=base_token,quote_token,dex,network&pools=10")
}

func TestOnchainToken(t *testing.T) {
	ctx, rec := record(t)
	got, err := client.OnchainToken(ctx,
		"eth",
		weth,
		onchain.WithInclude("top_pools"),
		onchain.WithIncludeComposition(true),
		onchain.WithIncludeInactiveSource(true),
	)
	check(t, rec, got, err, "onchain/networks/eth/tokens/"+weth+"?include=top_pools&include_composition=true&include_inactive_source=true")
}

func TestOnchainTokensMulti(t *testing.T) {
	ctx, rec := record(t)
	got, err := client.OnchainTokensMulti(ctx,
		"eth",
		[]string{weth, usdc},
		onchain.WithInclude("top_pools"),
		onchain.WithIncludeComposition(true),
		onchain.WithIncludeInactiveSource(true),
	)
	check(t, rec, got, err, "onchain/networks/eth/tokens/multi/"+weth+","+usdc+"?include=top_pools&include_composition=true&include_inactive_source=true")
}

func TestOnchainTokensAcrossNetworks(t *testing.T) {
	ctx, rec := record(t)
	got, err := client.OnchainTokensAcrossNetworks(ctx,
		[]string{"eth:" + weth, "solana:" + wsol},
		onchain.WithInclude("top_pools"),
		onchain.WithIncludeComposition(true),
		onchain.WithIncludeInactiveSource(true),
	)
	checkPaid(t, rec, got, err, "onchain/tokens/multi?tokens=eth:"+weth+",solana:"+wsol+
		"&include=top_pools&include_composition=true&include_inactive_source=true")
}

func TestOnchainTokenInfo(t *testing.T) {
	ctx, rec := record(t)
	got, err := client.OnchainTokenInfo(ctx,
		"eth",
		weth,
	)
	check(t, rec, got, err, "onchain/networks/eth/tokens/"+weth+"/info")
}

func TestOnchainTokensInfoRecentlyUpdated(t *testing.T) {
	ctx, rec := record(t)
	got, err := client.OnchainTokensInfoRecentlyUpdated(ctx,
		onchain.WithInclude("network"),
		onchain.WithNetwork("eth"),
	)
	check(t, rec, got, err, "onchain/tokens/info_recently_updated?include=network&network=eth")
}

func TestOnchainPoolOHLCV(t *testing.T) {
	before := daysAgo(1)
	ctx, rec := record(t)
	got, err := client.OnchainPoolOHLCV(ctx,
		"eth",
		ethPool,
		onchain.TimeframeHour,
		onchain.WithAggregate("4"),
		onchain.WithBeforeTimestamp(before.Unix()),
		onchain.WithLimit(50),
		onchain.WithCurrency("usd"),
		onchain.WithToken("base"),
		onchain.WithIncludeEmptyIntervals(true),
	)
	check(t, rec, got, err, "onchain/networks/eth/pools/"+ethPool+"/ohlcv/hour?aggregate=4&limit=50&currency=usd&include_empty_intervals=true&token=base&before_timestamp="+unix(before))
}

func TestOnchainTokenOHLCV(t *testing.T) {
	before := daysAgo(1)
	ctx, rec := record(t)
	got, err := client.OnchainTokenOHLCV(ctx,
		"eth",
		weth,
		onchain.TimeframeHour,
		onchain.WithAggregate("4"),
		onchain.WithBeforeTimestamp(before.Unix()),
		onchain.WithLimit(50),
		onchain.WithCurrency("usd"),
		onchain.WithIncludeEmptyIntervals(true),
		onchain.WithIncludeInactiveSource(true),
	)
	checkPaid(t, rec, got, err, "onchain/networks/eth/tokens/"+weth+"/ohlcv/hour?aggregate=4&limit=50&currency=usd&include_empty_intervals=true&include_inactive_source=true&before_timestamp="+unix(before))
}

func TestOnchainPoolTrades(t *testing.T) {
	t.Run("demo options", func(t *testing.T) {
		ctx, rec := record(t)
		got, err := client.OnchainPoolTrades(ctx,
			"eth",
			ethPool,
			onchain.WithTradeVolumeInUsdGreaterThan(1),
			onchain.WithToken("base"),
			onchain.WithIncludeAnomalous(true),
		)
		check(t, rec, got, err, "onchain/networks/eth/pools/"+ethPool+"/trades?trade_volume_in_usd_greater_than=1&token=base&include_anomalous=true")
	})
	t.Run("paid options", func(t *testing.T) {
		ctx, rec := record(t)
		got, err := client.OnchainPoolTrades(ctx,
			"eth",
			ethPool,
			onchain.WithTradeVolumeInUsdGreaterThan(1),
			onchain.WithToken("base"),
			onchain.WithIncludeAnomalous(true),
			onchain.WithTradingPeriod("7d"),
			onchain.WithCursor("cursor"),
			onchain.WithPerPage(50),
		)
		checkPaid(t, rec, got, err, "onchain/networks/eth/pools/"+ethPool+"/trades?trade_volume_in_usd_greater_than=1&token=base&include_anomalous=true"+
			"&trading_period=7d&cursor=cursor&per_page=50")
	})
}

func TestOnchainPoolTradesRange(t *testing.T) {
	from, to := daysAgo(8).Format("2006-01-02"), daysAgo(1).Format("2006-01-02")
	ctx, rec := record(t)
	got, err := client.OnchainPoolTradesRange(ctx,
		"eth",
		ethPool,
		from,
		to,
		onchain.WithTradeVolumeInUsdGreaterThan(1),
		onchain.WithToken("base"),
		onchain.WithIncludeAnomalous(true),
		onchain.WithCursor("cursor"),
		onchain.WithPerPage(50),
	)
	checkPaid(t, rec, got, err, "onchain/networks/eth/pools/"+ethPool+"/trades/range?trade_volume_in_usd_greater_than=1&token=base&include_anomalous=true"+
		"&cursor=cursor&per_page=50&from="+from+"&to="+to)
}

func TestOnchainPoolLiquidityEvents(t *testing.T) {
	ctx, rec := record(t)
	got, err := client.OnchainPoolLiquidityEvents(ctx,
		"eth",
		ethPool,
		onchain.WithKind("add"),
		onchain.WithVolumeInUsdGreaterThan(1),
		onchain.WithCursor("cursor"),
		onchain.WithPerPage(50),
	)
	checkPaid(t, rec, got, err, "onchain/networks/eth/pools/"+ethPool+"/liquidity_events?kind=add&volume_in_usd_greater_than=1&cursor=cursor&per_page=50")
}

func TestOnchainTokenTrades(t *testing.T) {
	ctx, rec := record(t)
	got, err := client.OnchainTokenTrades(ctx,
		"eth",
		weth,
		onchain.WithTradeVolumeInUsdGreaterThan(1),
		onchain.WithIncludeAnomalous(true),
		onchain.WithTradingPeriod("7d"),
		onchain.WithCursor("cursor"),
		onchain.WithPerPage(50),
	)
	checkPaid(t, rec, got, err, "onchain/networks/eth/tokens/"+weth+"/trades?trade_volume_in_usd_greater_than=1&include_anomalous=true&trading_period=7d&cursor=cursor&per_page=50")
}

func TestOnchainTokenTradesRange(t *testing.T) {
	from, to := daysAgo(8).Format("2006-01-02"), daysAgo(1).Format("2006-01-02")
	ctx, rec := record(t)
	got, err := client.OnchainTokenTradesRange(ctx,
		"eth",
		weth,
		from,
		to,
		onchain.WithTradeVolumeInUsdGreaterThan(1),
		onchain.WithIncludeAnomalous(true),
		onchain.WithCursor("cursor"),
		onchain.WithPerPage(50),
	)
	checkPaid(t, rec, got, err, "onchain/networks/eth/tokens/"+weth+"/trades/range?trade_volume_in_usd_greater_than=1&include_anomalous=true"+
		"&cursor=cursor&per_page=50&from="+from+"&to="+to)
}

func TestOnchainTokenTopTraders(t *testing.T) {
	ctx, rec := record(t)
	got, err := client.OnchainTokenTopTraders(ctx,
		"eth",
		weth,
		onchain.WithTraders("20"),
		onchain.WithSort("realized_pnl_usd_desc"),
		onchain.WithIncludeAddressLabel(true),
	)
	checkPaid(t, rec, got, err, "onchain/networks/eth/tokens/"+weth+"/top_traders?traders=20&sort=realized_pnl_usd_desc&include_address_label=true")
}

func TestOnchainWalletBalances(t *testing.T) {
	ctx, rec := record(t)
	got, err := client.OnchainWalletBalances(ctx,
		wallet,
		[]string{"eth", "base"},
		onchain.WithSort("value_usd_desc"),
		onchain.WithTokenType("non_native"),
		onchain.WithValueUsdMin(1),
		onchain.WithReserveInUsdMin(1),
		onchain.WithPage(1),
		onchain.WithPerPage(50),
	)
	checkPaid(t, rec, got, err, "onchain/wallets/"+wallet+"/balances?networks=eth,base&sort=value_usd_desc&token_type=non_native"+
		"&value_usd_min=1&reserve_in_usd_min=1&page=1&per_page=50")
}

func TestOnchainWalletTransfers(t *testing.T) {
	from, to := daysAgo(8).Format("2006-01-02"), daysAgo(1).Format("2006-01-02")
	ctx, rec := record(t)
	got, err := client.OnchainWalletTransfers(ctx,
		"eth",
		wallet,
		onchain.WithToken(weth),
		onchain.WithTimeRange(from, to),
		onchain.WithDirection("in"),
		onchain.WithCursor("cursor"),
		onchain.WithPerPage(50),
	)
	checkPaid(t, rec, got, err, "onchain/networks/eth/wallets/"+wallet+"/transfers?direction=in&cursor=cursor&per_page=50&token="+weth+"&from="+from+"&to="+to)
}

func TestOnchainWalletTrades(t *testing.T) {
	from, to := daysAgo(8).Format("2006-01-02"), daysAgo(1).Format("2006-01-02")
	ctx, rec := record(t)
	got, err := client.OnchainWalletTrades(ctx,
		"eth",
		wallet,
		onchain.WithToken(weth),
		onchain.WithTimeRange(from, to),
		onchain.WithIncludeAnomalous(true),
		onchain.WithCursor("cursor"),
		onchain.WithPerPage(50),
	)
	checkPaid(t, rec, got, err, "onchain/networks/eth/wallets/"+wallet+"/trades?include_anomalous=true&cursor=cursor&per_page=50&token="+weth+"&from="+from+"&to="+to)
}

func TestOnchainWalletPnl(t *testing.T) {
	ctx, rec := record(t)
	got, err := client.OnchainWalletPnl(ctx,
		wallet,
		[]string{"eth", "base"},
		onchain.WithSort("realized_pnl_usd_desc"),
		onchain.WithPage(1),
		onchain.WithPerPage(50),
	)
	checkPaid(t, rec, got, err, "onchain/wallets/"+wallet+"/pnl?networks=eth,base&sort=realized_pnl_usd_desc&page=1&per_page=50")
}

func TestOnchainTokenTopHolders(t *testing.T) {
	ctx, rec := record(t)
	got, err := client.OnchainTokenTopHolders(ctx,
		"eth",
		weth,
		onchain.WithHolders("20"),
		onchain.WithIncludePnlDetails(true),
	)
	checkPaid(t, rec, got, err, "onchain/networks/eth/tokens/"+weth+"/top_holders?holders=20&include_pnl_details=true")
}

func TestOnchainTokenHoldersChart(t *testing.T) {
	ctx, rec := record(t)
	got, err := client.OnchainTokenHoldersChart(ctx,
		"eth",
		weth,
		onchain.WithDays("30"),
	)
	checkPaid(t, rec, got, err, "onchain/networks/eth/tokens/"+weth+"/holders_chart?days=30")
}

func TestOnchainCategories(t *testing.T) {
	ctx, rec := record(t)
	got, err := client.OnchainCategories(ctx,
		onchain.WithPage(1),
		onchain.WithSort("h24_volume_usd_desc"),
	)
	checkPaid(t, rec, got, err, "onchain/categories?page=1&sort=h24_volume_usd_desc")
}

func TestOnchainCategoryPools(t *testing.T) {
	ctx, rec := record(t)
	got, err := client.OnchainCategoryPools(ctx,
		"pump-fun",
		onchain.WithInclude("base_token", "quote_token", "dex", "network"),
		onchain.WithPage(1),
		onchain.WithSort("h24_volume_usd_desc"),
	)
	checkPaid(t, rec, got, err, "onchain/categories/pump-fun/pools?include=base_token,quote_token,dex,network&page=1&sort=h24_volume_usd_desc")
}
