//go:build integration

package integration

import (
	"testing"

	"github.com/JulianToledano/goingecko/v3/api/coins"
)

func TestCoinsList(t *testing.T) {
	ctx, rec := record(t)
	got, err := client.CoinsList(ctx,
		coins.WithIncludePlatform(true),
		coins.WithStatus("active"),
	)
	check(t, rec, got, err, "coins/list?include_platform=true&status=active")
}

func TestCoinsListNew(t *testing.T) {
	ctx, rec := record(t)
	got, err := client.CoinsListNew(ctx)
	checkPaid(t, rec, got, err, "coins/list/new")
}

func TestCoinsTopGainersLosers(t *testing.T) {
	ctx, rec := record(t)
	got, err := client.CoinsTopGainersLosers(ctx,
		"usd",
		coins.WithTopGainersLosersDuration("7d"),
		coins.WithTopGainersLosersPriceChangePercentage([]string{"1h", "24h", "7d", "14d", "30d", "60d", "200d", "1y"}),
		coins.WithTopCoins("300"),
	)
	checkPaid(t, rec, got, err, "coins/top_gainers_losers?vs_currency=usd&duration=7d&price_change_percentage=1h,24h,7d,14d,30d,60d,200d,1y&top_coins=300")
}

func TestCoinsMarket(t *testing.T) {
	ctx, rec := record(t)
	got, err := client.CoinsMarket(ctx,
		"usd",
		coins.WithIDs([]string{"ethereum", "solana"}),
		coins.WithCategory("layer-1"),
		coins.WithOrder("volume_desc"),
		coins.WithPerPage(50),
		coins.WithPage(1),
		coins.WithSparkline(true),
		coins.WithPriceChangePercentage([]string{"1h", "24h", "7d", "14d", "30d", "200d", "1y"}),
	)
	check(t, rec, got, err, "coins/markets?vs_currency=usd&ids=ethereum,solana&category=layer-1&order=volume_desc&per_page=50&page=1"+
		"&sparkline=true&price_change_percentage=1h,24h,7d,14d,30d,200d,1y")
}

func TestCoinsId(t *testing.T) {
	ctx, rec := record(t)
	got, err := client.CoinsId(ctx,
		"ethereum",
		coins.WithLocalization(true),
		coins.WithTickers(true),
		coins.WithMarketData(true),
		coins.WithCommunityData(true),
		coins.WithDeveloperData(true),
		coins.WithCoinSparkline(true),
	)
	check(t, rec, got, err, "coins/ethereum?localization=true&tickers=true&market_data=true"+
		"&community_data=true&developer_data=true&sparkline=true")
}

func TestCoinsIdTickers(t *testing.T) {
	ctx, rec := record(t)
	got, err := client.CoinsIdTickers(ctx,
		"ethereum",
		coins.WithExchangeId("binance,kraken"),
		coins.WithIncludeExchangeLogo(true),
		coins.WithIdTickersPage(1),
		coins.WithIdTickersOrder("volume_desc"),
		coins.WithDepth("true"),
	)
	check(t, rec, got, err, "coins/ethereum/tickers?exchange_ids=binance,kraken&include_exchange_logo=true&page=1&order=volume_desc&depth=true")
}

func TestCoinsIdHistory(t *testing.T) {
	date := daysAgo(30).Format("02-01-2006")
	ctx, rec := record(t)
	got, err := client.CoinsIdHistory(ctx,
		"ethereum",
		date,
		coins.WithLocalizationIdHistoryOption(true),
	)
	check(t, rec, got, err, "coins/ethereum/history?localization=true&date="+date)
}

func TestCoinsIdMarketChart(t *testing.T) {
	ctx, rec := record(t)
	got, err := client.CoinsIdMarketChart(ctx,
		"ethereum",
		"usd",
		"30",
		coins.WithIntervalIdMarketChart("daily"),
		coins.WithPrecisionIdMarketChart("2"),
	)
	check(t, rec, got, err, "coins/ethereum/market_chart?vs_currency=usd&days=30&interval=daily&precision=2")
}

func TestCoinsIdMarketChartRange(t *testing.T) {
	from, to := unix(daysAgo(30)), unix(daysAgo(1))
	ctx, rec := record(t)
	got, err := client.CoinsIdMarketChartRange(ctx,
		"ethereum",
		"usd",
		from,
		to,
		coins.WithIntervalIdMarketChartRange("daily"),
		coins.WithPrecisionIdMarketChartRange("2"),
	)
	check(t, rec, got, err, "coins/ethereum/market_chart/range?vs_currency=usd&interval=daily&precision=2&from="+from+"&to="+to)
}

func TestCoinsOhlc(t *testing.T) {
	t.Run("demo options", func(t *testing.T) {
		ctx, rec := record(t)
		got, err := client.CoinsOhlc(ctx,
			"ethereum",
			"usd",
			"30",
			coins.WithOhlcPrecisionOption("2"),
		)
		check(t, rec, got, err, "coins/ethereum/ohlc?vs_currency=usd&days=30&precision=2")
	})
	t.Run("paid options", func(t *testing.T) {
		ctx, rec := record(t)
		got, err := client.CoinsOhlc(ctx,
			"ethereum",
			"usd",
			"30",
			coins.WithOhlcIntervalOption("daily"),
			coins.WithOhlcPrecisionOption("2"),
		)
		checkPaid(t, rec, got, err, "coins/ethereum/ohlc?vs_currency=usd&days=30&interval=daily&precision=2")
	})
}

func TestCoinsOhlcRange(t *testing.T) {
	from, to := unix(daysAgo(30)), unix(daysAgo(1))
	ctx, rec := record(t)
	got, err := client.CoinsOhlcRange(ctx,
		"ethereum",
		"usd",
		from,
		to,
		"daily",
	)
	checkPaid(t, rec, got, err, "coins/ethereum/ohlc/range?vs_currency=usd&interval=daily&from="+from+"&to="+to)
}

func TestCoinsIdSupplyBreakdown(t *testing.T) {
	ctx, rec := record(t)
	got, err := client.CoinsIdSupplyBreakdown(ctx, "uniswap")
	checkPaid(t, rec, got, err, "coins/uniswap/supply_breakdown")
}

func TestCoinsIdCirculatingSupplyChart(t *testing.T) {
	ctx, rec := record(t)
	got, err := client.CoinsIdCirculatingSupplyChart(ctx,
		"ethereum",
		"30",
		coins.WithIntervalIdCirculatingSupplyChart("daily"),
	)
	checkPaid(t, rec, got, err, "coins/ethereum/circulating_supply_chart?days=30&interval=daily")
}

func TestCoinsIdCirculatingSupplyChartRange(t *testing.T) {
	from, to := unix(daysAgo(30)), unix(daysAgo(1))
	ctx, rec := record(t)
	got, err := client.CoinsIdCirculatingSupplyChartRange(ctx,
		"ethereum",
		from,
		to,
	)
	checkPaid(t, rec, got, err, "coins/ethereum/circulating_supply_chart/range?from="+from+"&to="+to)
}

func TestCoinsIdTotalSupplyChart(t *testing.T) {
	ctx, rec := record(t)
	got, err := client.CoinsIdTotalSupplyChart(ctx,
		"ethereum",
		"30",
		coins.WithIntervalIdTotalSupplyChart("daily"),
	)
	checkPaid(t, rec, got, err, "coins/ethereum/total_supply_chart?days=30&interval=daily")
}

func TestCoinsIdTotalSupplyChartRange(t *testing.T) {
	from, to := unix(daysAgo(30)), unix(daysAgo(1))
	ctx, rec := record(t)
	got, err := client.CoinsIdTotalSupplyChartRange(ctx,
		"ethereum",
		from,
		to,
	)
	checkPaid(t, rec, got, err, "coins/ethereum/total_supply_chart/range?from="+from+"&to="+to)
}
