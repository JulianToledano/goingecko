//go:build integration

package integration

import (
	"testing"

	"github.com/JulianToledano/goingecko/v3/api/assetPlatforms"
	"github.com/JulianToledano/goingecko/v3/api/categories"
	"github.com/JulianToledano/goingecko/v3/api/contract"
	"github.com/JulianToledano/goingecko/v3/api/derivatives"
	"github.com/JulianToledano/goingecko/v3/api/exchanges"
	"github.com/JulianToledano/goingecko/v3/api/global"
	"github.com/JulianToledano/goingecko/v3/api/nfts"
	"github.com/JulianToledano/goingecko/v3/api/publicTreasury"
	"github.com/JulianToledano/goingecko/v3/api/simple"
)

const (
	usdc          = "0xa0b86991c6218b36c1d19d4a2e9eb0ce3606eb48"
	pudgyPenguins = "0xBd3531dA5CF5857e7CfAA92426877b022e612cf8"
)

func TestPing(t *testing.T) {
	ctx, rec := record(t)
	got, err := client.Ping(ctx)
	check(t, rec, got, err, "ping")
}

func TestSimplePrice(t *testing.T) {
	ctx, rec := record(t)
	got, err := client.SimplePrice(ctx,
		"bitcoin,ethereum",
		"usd,eur",
		true,
		simple.WithIncludeMarketCapOption(true),
		simple.WithIncludeDayVolumeOption(true),
		simple.WithIncludeDayChangeOption(true),
		simple.WithIncludeLastTimeUpdatedAtOption(true),
		simple.WithPrecisionOption("2"),
	)
	check(t, rec, got, err, "simple/price?ids=bitcoin,ethereum&vs_currencies=usd,eur&include_market_cap=true&include_24hr_vol=true"+
		"&include_24hr_change=true&include_last_updated_at=true&precision=2")
}

func TestSimpleTokenPrice(t *testing.T) {
	ctx, rec := record(t)
	got, err := client.SimpleTokenPrice(ctx,
		"ethereum",
		usdc,
		"usd,eur",
		simple.WithIncludeMarketCapOption(true),
		simple.WithIncludeDayVolumeOption(true),
		simple.WithIncludeDayChangeOption(true),
		simple.WithIncludeLastTimeUpdatedAtOption(true),
		simple.WithPrecisionOption("2"),
	)
	check(t, rec, got, err, "simple/token_price/ethereum?vs_currencies=usd,eur&include_market_cap=true&include_24hr_vol=true"+
		"&include_24hr_change=true&include_last_updated_at=true&precision=2&contract_addresses="+usdc)
}

func TestSimpleSupportedVsCurrency(t *testing.T) {
	ctx, rec := record(t)
	got, err := client.SimpleSupportedVsCurrency(ctx)
	check(t, rec, got, err, "simple/supported_vs_currencies")
}

func TestContractInfo(t *testing.T) {
	ctx, rec := record(t)
	got, err := client.ContractInfo(ctx,
		"ethereum",
		usdc,
	)
	check(t, rec, got, err, "coins/ethereum/contract/"+usdc)
}

func TestContractMarketChart(t *testing.T) {
	ctx, rec := record(t)
	got, err := client.ContractMarketChart(ctx,
		"ethereum",
		usdc,
		"usd",
		"30",
		contract.WithIntervalOption("daily"),
		contract.WithPrecisionOption("2"),
	)
	check(t, rec, got, err, "coins/ethereum/contract/"+usdc+"/market_chart?vs_currency=usd&days=30&interval=daily&precision=2")
}

func TestContractMarketChartRange(t *testing.T) {
	from, to := unix(daysAgo(30)), unix(daysAgo(1))
	ctx, rec := record(t)
	got, err := client.ContractMarketChartRange(ctx,
		"ethereum",
		usdc,
		"usd",
		from,
		to,
		contract.WithIntervalOption("daily"),
		contract.WithPrecisionOption("2"),
	)
	check(t, rec, got, err, "coins/ethereum/contract/"+usdc+"/market_chart/range?vs_currency=usd&interval=daily&precision=2&from="+from+"&to="+to)
}

func TestAssetPlatforms(t *testing.T) {
	t.Run("all", func(t *testing.T) {
		ctx, rec := record(t)
		got, err := client.AssetPlatforms(ctx)
		check(t, rec, got, err, "asset_platforms")
	})
	t.Run("nft filter", func(t *testing.T) {
		ctx, rec := record(t)
		got, err := client.AssetPlatforms(ctx, assetPlatforms.WithFilter("nft"))
		check(t, rec, got, err, "asset_platforms?filter=nft")
	})
}

func TestCategoriesList(t *testing.T) {
	ctx, rec := record(t)
	got, err := client.CategoriesList(ctx)
	check(t, rec, got, err, "coins/categories/list")
}

func TestCategories(t *testing.T) {
	ctx, rec := record(t)
	got, err := client.Categories(ctx, categories.WithOrderOption("market_cap_desc"))
	check(t, rec, got, err, "coins/categories?order=market_cap_desc")
}

func TestExchanges(t *testing.T) {
	ctx, rec := record(t)
	got, err := client.Exchanges(ctx,
		exchanges.WithPerPageExchagesOption(50),
		exchanges.WithPageExchagesOption(1),
	)
	check(t, rec, got, err, "exchanges?per_page=50&page=1")
}

func TestExchangesList(t *testing.T) {
	ctx, rec := record(t)
	got, err := client.ExchangesList(ctx, exchanges.WithStatus("inactive"))
	check(t, rec, got, err, "exchanges/list?status=inactive")
}

func TestExchangesId(t *testing.T) {
	ctx, rec := record(t)
	got, err := client.ExchangesId(ctx, "binance")
	check(t, rec, got, err, "exchanges/binance")
}

func TestExchangesIdTickers(t *testing.T) {
	ctx, rec := record(t)
	got, err := client.ExchangesIdTickers(ctx,
		"binance",
		exchanges.WithCoinIdsTickers([]string{"bitcoin", "ethereum"}),
		exchanges.WithIncludeExchangeLogoTickers(true),
		exchanges.WithPageTickers(1),
		exchanges.WithDepthTickers(true),
		exchanges.WithOrderTickers("volume_desc"),
	)
	check(t, rec, got, err, "exchanges/binance/tickers?coin_ids=bitcoin,ethereum&include_exchange_logo=true&page=1&depth=true&order=volume_desc")
}

func TestExchangesIdVolumeChart(t *testing.T) {
	ctx, rec := record(t)
	got, err := client.ExchangesIdVolumeChart(ctx,
		"binance",
		"7",
	)
	check(t, rec, got, err, "exchanges/binance/volume_chart?days=7")
}

func TestExchangesIdVolumeChartRange(t *testing.T) {
	from, to := unix(daysAgo(30)), unix(daysAgo(1))
	ctx, rec := record(t)
	got, err := client.ExchangesIdVolumeChartRange(ctx,
		"binance",
		from,
		to,
	)
	checkPaid(t, rec, got, err, "exchanges/binance/volume_chart/range?from="+from+"&to="+to)
}

func TestDerivatives(t *testing.T) {
	ctx, rec := record(t)
	got, err := client.Derivatives(ctx)
	check(t, rec, got, err, "derivatives")
}

func TestDerivativesExchanges(t *testing.T) {
	ctx, rec := record(t)
	got, err := client.DerivativesExchanges(ctx,
		derivatives.WithOrderDerivativesExchanges("open_interest_btc_desc"),
		derivatives.WithPerPageDerivativesExchanges(50),
		derivatives.WithPageDerivativesExchanges(1),
	)
	check(t, rec, got, err, "derivatives/exchanges?order=open_interest_btc_desc&per_page=50&page=1")
}

func TestDerivativesExchangesId(t *testing.T) {
	ctx, rec := record(t)
	got, err := client.DerivativesExchangesId(ctx,
		"binance_futures",
		derivatives.WithIncludeTickersExchangesById("all"),
	)
	check(t, rec, got, err, "derivatives/exchanges/binance_futures?include_tickers=all")
}

func TestDerivativesExchangesList(t *testing.T) {
	ctx, rec := record(t)
	got, err := client.DerivativesExchangesList(ctx)
	check(t, rec, got, err, "derivatives/exchanges/list")
}

func TestNftsList(t *testing.T) {
	ctx, rec := record(t)
	got, err := client.NftsList(ctx,
		nfts.WithOrder("market_cap_usd_desc"),
		nfts.WithPerPage(50),
		nfts.WithPage(1),
	)
	check(t, rec, got, err, "nfts/list?order=market_cap_usd_desc&per_page=50&page=1")
}

func TestNftsId(t *testing.T) {
	ctx, rec := record(t)
	got, err := client.NftsId(ctx, "pudgy-penguins")
	check(t, rec, got, err, "nfts/pudgy-penguins")
}

func TestNftsContract(t *testing.T) {
	ctx, rec := record(t)
	got, err := client.NftsContract(ctx,
		"ethereum",
		pudgyPenguins,
	)
	check(t, rec, got, err, "nfts/ethereum/contract/"+pudgyPenguins)
}

func TestNftsMarkets(t *testing.T) {
	ctx, rec := record(t)
	got, err := client.NftsMarkets(ctx,
		nfts.WithNftsMarketsAssetPlatformID("ethereum"),
		nfts.WithNftsMarketsOrder("market_cap_usd_desc"),
		nfts.WithNftsMarketsPerPage(50),
		nfts.WithNftsMarketsPage(1),
	)
	checkPaid(t, rec, got, err, "nfts/markets?asset_platform_id=ethereum&order=market_cap_usd_desc&per_page=50&page=1")
}

func TestNftsIdMarketChart(t *testing.T) {
	ctx, rec := record(t)
	got, err := client.NftsIdMarketChart(ctx,
		"pudgy-penguins",
		"30",
	)
	checkPaid(t, rec, got, err, "nfts/pudgy-penguins/market_chart?days=30")
}

func TestNftsContractMarketChart(t *testing.T) {
	ctx, rec := record(t)
	got, err := client.NftsContractMarketChart(ctx,
		"ethereum",
		pudgyPenguins,
		"30",
	)
	checkPaid(t, rec, got, err, "nfts/ethereum/contract/"+pudgyPenguins+"/market_chart?days=30")
}

func TestNftsIdTickers(t *testing.T) {
	ctx, rec := record(t)
	got, err := client.NftsIdTickers(ctx, "pudgy-penguins")
	checkPaid(t, rec, got, err, "nfts/pudgy-penguins/tickers")
}

func TestEntitiesList(t *testing.T) {
	ctx, rec := record(t)
	got, err := client.EntitiesList(ctx,
		publicTreasury.WithEntitiesEntityType("company"),
		publicTreasury.WithEntitiesPerPage(50),
		publicTreasury.WithEntitiesPage(1),
	)
	check(t, rec, got, err, "entities/list?entity_type=company&per_page=50&page=1")
}

func TestPublicTreasuryCoinId(t *testing.T) {
	ctx, rec := record(t)
	got, err := client.PublicTreasuryCoinId(ctx,
		"bitcoin",
		publicTreasury.WithPublicTreasuryPerPage(50),
		publicTreasury.WithPublicTreasuryPage(1),
		publicTreasury.WithPublicTreasuryOrder("total_holdings_usd_desc"),
	)
	check(t, rec, got, err, "companies/public_treasury/bitcoin?per_page=50&page=1&order=total_holdings_usd_desc")
}

func TestPublicTreasuryCoinIdByEntity(t *testing.T) {
	ctx, rec := record(t)
	got, err := client.PublicTreasuryCoinIdByEntity(ctx,
		"governments",
		"bitcoin",
		publicTreasury.WithPublicTreasuryPerPage(50),
		publicTreasury.WithPublicTreasuryPage(1),
		publicTreasury.WithPublicTreasuryOrder("total_holdings_usd_desc"),
	)
	check(t, rec, got, err, "governments/public_treasury/bitcoin?per_page=50&page=1&order=total_holdings_usd_desc")
}

func TestPublicTreasuryEntity(t *testing.T) {
	ctx, rec := record(t)
	got, err := client.PublicTreasuryEntity(ctx,
		"strategy",
		publicTreasury.WithHoldingAmountChange("7d,30d,1y"),
		publicTreasury.WithHoldingChangePercentage("7d,30d,1y"),
	)
	check(t, rec, got, err, "public_treasury/strategy?holding_amount_change=7d,30d,1y&holding_change_percentage=7d,30d,1y")
}

func TestPublicTreasuryHoldingChart(t *testing.T) {
	ctx, rec := record(t)
	got, err := client.PublicTreasuryHoldingChart(ctx,
		"strategy",
		"bitcoin",
		publicTreasury.WithHoldingChartDays("365"),
		publicTreasury.WithHoldingChartIncludeEmptyIntervals(true),
	)
	check(t, rec, got, err, "public_treasury/strategy/bitcoin/holding_chart?days=365&include_empty_intervals=true")
}

func TestPublicTreasuryTransactionHistory(t *testing.T) {
	ctx, rec := record(t)
	got, err := client.PublicTreasuryTransactionHistory(ctx,
		"strategy",
		publicTreasury.WithTransactionHistoryPerPage(50),
		publicTreasury.WithTransactionHistoryPage(1),
		publicTreasury.WithTransactionHistoryOrder("date_desc"),
		publicTreasury.WithTransactionHistoryCoinIDs("bitcoin"),
	)
	check(t, rec, got, err, "public_treasury/strategy/transaction_history?per_page=50&page=1&order=date_desc&coin_ids=bitcoin")
}

func TestKey(t *testing.T) {
	ctx, rec := record(t)
	got, err := client.Key(ctx)
	checkPaid(t, rec, got, err, "key")
}

func TestTokenListsAll(t *testing.T) {
	ctx, rec := record(t)
	got, err := client.TokenListsAll(ctx, "ethereum")
	check(t, rec, got, err, "token_lists/ethereum/all.json")
}

func TestExchangeRates(t *testing.T) {
	ctx, rec := record(t)
	got, err := client.ExchangeRates(ctx)
	check(t, rec, got, err, "exchange_rates")
}

func TestSearch(t *testing.T) {
	ctx, rec := record(t)
	got, err := client.Search(ctx, "ethereum")
	check(t, rec, got, err, "search?query=ethereum")
}

func TestTrending(t *testing.T) {
	ctx, rec := record(t)
	got, err := client.Trending(ctx)
	check(t, rec, got, err, "search/trending")
}

func TestGlobal(t *testing.T) {
	ctx, rec := record(t)
	got, err := client.Global(ctx)
	check(t, rec, got, err, "global")
}

func TestDecentralizedFinanceDEFI(t *testing.T) {
	ctx, rec := record(t)
	got, err := client.DecentralizedFinanceDEFI(ctx)
	check(t, rec, got, err, "global/decentralized_finance_defi")
}

func TestGlobalMarketCapChart(t *testing.T) {
	ctx, rec := record(t)
	got, err := client.GlobalMarketCapChart(ctx,
		"30",
		global.WithGlobalMarketCapChartVsCurrency("usd"),
	)
	checkPaid(t, rec, got, err, "global/market_cap_chart?days=30&vs_currency=usd")
}
