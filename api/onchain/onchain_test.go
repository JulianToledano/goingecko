package onchain

import (
	"context"
	"errors"
	"net/url"
	"reflect"
	"testing"

	"github.com/JulianToledano/goingecko/v3/api/onchain/types"
)

const testBaseURL = "https://api.coingecko.com/api/v3"

type testClient struct {
	requestURL string
	response   []byte
	err        error
}

func (c *testClient) MakeReq(_ context.Context, requestURL string) ([]byte, error) {
	c.requestURL = requestURL
	return c.response, c.err
}

func TestOnchainClient_Requests(t *testing.T) {
	ctx := context.Background()

	tests := []struct {
		name      string
		call      func(c *OnchainClient) error
		wantPath  string
		wantQuery url.Values
	}{
		{
			name: "OnchainSimpleTokenPrice",
			call: func(c *OnchainClient) error {
				_, err := c.OnchainSimpleTokenPrice(ctx, "eth", []string{"0xa", "0xb"},
					WithIncludeMarketCap(true),
					WithMcapFdvFallback(true),
					WithInclude24hrVol(true),
					WithInclude24hrPriceChange(false),
					WithIncludeTotalReserveInUsd(true),
					WithIncludeInactiveSource(true),
				)
				return err
			},
			wantPath: "/api/v3/onchain/simple/networks/eth/token_price/0xa,0xb",
			wantQuery: url.Values{
				"include_market_cap":           {"true"},
				"mcap_fdv_fallback":            {"true"},
				"include_24hr_vol":             {"true"},
				"include_24hr_price_change":    {"false"},
				"include_total_reserve_in_usd": {"true"},
				"include_inactive_source":      {"true"},
			},
		},
		{
			name: "OnchainSimpleTokenPriceAcrossNetworks",
			call: func(c *OnchainClient) error {
				_, err := c.OnchainSimpleTokenPriceAcrossNetworks(ctx, []string{"eth:0xa", "solana:abc"}, WithIncludeMarketCap(true))
				return err
			},
			wantPath:  "/api/v3/onchain/simple/token_price/multi",
			wantQuery: url.Values{"tokens": {"eth:0xa,solana:abc"}, "include_market_cap": {"true"}},
		},
		{
			name: "OnchainSearchPools",
			call: func(c *OnchainClient) error {
				_, err := c.OnchainSearchPools(ctx, "weth", WithNetwork("eth"), WithInclude("base_token", "dex"), WithPage(2))
				return err
			},
			wantPath:  "/api/v3/onchain/search/pools",
			wantQuery: url.Values{"query": {"weth"}, "network": {"eth"}, "include": {"base_token,dex"}, "page": {"2"}},
		},
		{
			name: "OnchainSearchPoolsWithoutQuery",
			call: func(c *OnchainClient) error {
				_, err := c.OnchainSearchPools(ctx, "")
				return err
			},
			wantPath:  "/api/v3/onchain/search/pools",
			wantQuery: url.Values{},
		},
		{
			name: "OnchainNetworks",
			call: func(c *OnchainClient) error {
				_, err := c.OnchainNetworks(ctx, WithPage(3))
				return err
			},
			wantPath:  "/api/v3/onchain/networks",
			wantQuery: url.Values{"page": {"3"}},
		},
		{
			name: "OnchainNetworkDexes",
			call: func(c *OnchainClient) error {
				_, err := c.OnchainNetworkDexes(ctx, "eth", WithPage(1))
				return err
			},
			wantPath:  "/api/v3/onchain/networks/eth/dexes",
			wantQuery: url.Values{"page": {"1"}},
		},
		{
			name: "OnchainPool",
			call: func(c *OnchainClient) error {
				_, err := c.OnchainPool(ctx, "eth", "0xpool",
					WithInclude("base_token", "quote_token"),
					WithIncludeVolumeBreakdown(true),
					WithIncludeComposition(true),
				)
				return err
			},
			wantPath: "/api/v3/onchain/networks/eth/pools/0xpool",
			wantQuery: url.Values{
				"include":                  {"base_token,quote_token"},
				"include_volume_breakdown": {"true"},
				"include_composition":      {"true"},
			},
		},
		{
			name: "OnchainPoolsMulti",
			call: func(c *OnchainClient) error {
				_, err := c.OnchainPoolsMulti(ctx, "eth", []string{"0xp1", "0xp2"}, WithIncludeComposition(false))
				return err
			},
			wantPath:  "/api/v3/onchain/networks/eth/pools/multi/0xp1,0xp2",
			wantQuery: url.Values{"include_composition": {"false"}},
		},
		{
			name: "OnchainPoolInfo",
			call: func(c *OnchainClient) error {
				_, err := c.OnchainPoolInfo(ctx, "solana", "poolAddr", WithInclude("pool"))
				return err
			},
			wantPath:  "/api/v3/onchain/networks/solana/pools/poolAddr/info",
			wantQuery: url.Values{"include": {"pool"}},
		},
		{
			name: "OnchainNetworkPools",
			call: func(c *OnchainClient) error {
				_, err := c.OnchainNetworkPools(ctx, "eth", WithPage(2), WithSort("h24_volume_usd_desc"), WithIncludeGTCommunityData(true))
				return err
			},
			wantPath: "/api/v3/onchain/networks/eth/pools",
			wantQuery: url.Values{
				"page":                      {"2"},
				"sort":                      {"h24_volume_usd_desc"},
				"include_gt_community_data": {"true"},
			},
		},
		{
			name: "OnchainDexPools",
			call: func(c *OnchainClient) error {
				_, err := c.OnchainDexPools(ctx, "eth", "sushiswap", WithInclude("dex"))
				return err
			},
			wantPath:  "/api/v3/onchain/networks/eth/dexes/sushiswap/pools",
			wantQuery: url.Values{"include": {"dex"}},
		},
		{
			name: "OnchainTokenPools",
			call: func(c *OnchainClient) error {
				_, err := c.OnchainTokenPools(ctx, "eth", "0xtoken",
					WithIncludeInactiveSource(true),
					WithSort("h24_tx_count_desc"),
					WithPage(4),
					WithIncludeGTCommunityData(false),
				)
				return err
			},
			wantPath: "/api/v3/onchain/networks/eth/tokens/0xtoken/pools",
			wantQuery: url.Values{
				"include_inactive_source":   {"true"},
				"sort":                      {"h24_tx_count_desc"},
				"page":                      {"4"},
				"include_gt_community_data": {"false"},
			},
		},
		{
			name: "OnchainPoolsMegafilter",
			call: func(c *OnchainClient) error {
				_, err := c.OnchainPoolsMegafilter(ctx,
					WithNetworks("eth", "base"),
					WithDexes("uniswap_v3"),
					WithQuoteTokenAddresses("0xq1", "0xq2"),
					WithQuoteTokenPreset("rwa_stock"),
					WithInclude("network"),
					WithPage(2),
					WithSort("h24_volume_usd_desc"),
					WithFdvUsdMin(1000000),
					WithFdvUsdMax(2.5e9),
					WithReserveInUsdMin(10000.5),
					WithReserveInUsdMax(1e12),
					WithH24VolumeUsdMin(1),
					WithH24VolumeUsdMax(2),
					WithPoolCreatedHourMin(0.5),
					WithPoolCreatedHourMax(48),
					WithTxCountMin(10),
					WithTxCountMax(20),
					WithTxCountDuration("1h"),
					WithBuysMin(1),
					WithBuysMax(2),
					WithBuysDuration("5m"),
					WithSellsMin(3),
					WithSellsMax(4),
					WithSellsDuration("6h"),
					WithPriceChangePercentageMin(-10),
					WithPriceChangePercentageMax(10),
					WithPriceChangePercentageDuration("24h"),
					WithBuyTaxPercentageMin(0),
					WithBuyTaxPercentageMax(5),
					WithSellTaxPercentageMin(0),
					WithSellTaxPercentageMax(6),
					WithHolderCountMin(100),
					WithHolderCountMax(200),
					WithTop10HoldersPercentageMin(1),
					WithTop10HoldersPercentageMax(50),
					WithChecks("no_honeypot", "has_social"),
					WithIncludeUnknownHoneypotTokens(true),
				)
				return err
			},
			wantPath: "/api/v3/onchain/pools/megafilter",
			wantQuery: url.Values{
				"networks":                         {"eth,base"},
				"dexes":                            {"uniswap_v3"},
				"quote_token_addresses":            {"0xq1,0xq2"},
				"quote_token_preset":               {"rwa_stock"},
				"include":                          {"network"},
				"page":                             {"2"},
				"sort":                             {"h24_volume_usd_desc"},
				"fdv_usd_min":                      {"1000000"},
				"fdv_usd_max":                      {"2500000000"},
				"reserve_in_usd_min":               {"10000.5"},
				"reserve_in_usd_max":               {"1000000000000"},
				"h24_volume_usd_min":               {"1"},
				"h24_volume_usd_max":               {"2"},
				"pool_created_hour_min":            {"0.5"},
				"pool_created_hour_max":            {"48"},
				"tx_count_min":                     {"10"},
				"tx_count_max":                     {"20"},
				"tx_count_duration":                {"1h"},
				"buys_min":                         {"1"},
				"buys_max":                         {"2"},
				"buys_duration":                    {"5m"},
				"sells_min":                        {"3"},
				"sells_max":                        {"4"},
				"sells_duration":                   {"6h"},
				"price_change_percentage_min":      {"-10"},
				"price_change_percentage_max":      {"10"},
				"price_change_percentage_duration": {"24h"},
				"buy_tax_percentage_min":           {"0"},
				"buy_tax_percentage_max":           {"5"},
				"sell_tax_percentage_min":          {"0"},
				"sell_tax_percentage_max":          {"6"},
				"holder_count_min":                 {"100"},
				"holder_count_max":                 {"200"},
				"top_10_holders_percentage_min":    {"1"},
				"top_10_holders_percentage_max":    {"50"},
				"checks":                           {"no_honeypot,has_social"},
				"include_unknown_honeypot_tokens":  {"true"},
			},
		},
		{
			name: "OnchainNewPools",
			call: func(c *OnchainClient) error {
				_, err := c.OnchainNewPools(ctx, WithInclude("network"), WithPage(2), WithIncludeGTCommunityData(true))
				return err
			},
			wantPath:  "/api/v3/onchain/networks/new_pools",
			wantQuery: url.Values{"include": {"network"}, "page": {"2"}, "include_gt_community_data": {"true"}},
		},
		{
			name: "OnchainNetworkNewPools",
			call: func(c *OnchainClient) error {
				_, err := c.OnchainNetworkNewPools(ctx, "base")
				return err
			},
			wantPath:  "/api/v3/onchain/networks/base/new_pools",
			wantQuery: url.Values{},
		},
		{
			name: "OnchainTrendingPools",
			call: func(c *OnchainClient) error {
				_, err := c.OnchainTrendingPools(ctx, WithDuration("1h"), WithPage(1))
				return err
			},
			wantPath:  "/api/v3/onchain/networks/trending_pools",
			wantQuery: url.Values{"duration": {"1h"}, "page": {"1"}},
		},
		{
			name: "OnchainNetworkTrendingPools",
			call: func(c *OnchainClient) error {
				_, err := c.OnchainNetworkTrendingPools(ctx, "solana", WithDuration("5m"), WithIncludeGTCommunityData(true))
				return err
			},
			wantPath:  "/api/v3/onchain/networks/solana/trending_pools",
			wantQuery: url.Values{"duration": {"5m"}, "include_gt_community_data": {"true"}},
		},
		{
			name: "OnchainTrendingSearchPools",
			call: func(c *OnchainClient) error {
				_, err := c.OnchainTrendingSearchPools(ctx, WithPools(10), WithInclude("base_token"))
				return err
			},
			wantPath:  "/api/v3/onchain/pools/trending_search",
			wantQuery: url.Values{"pools": {"10"}, "include": {"base_token"}},
		},
		{
			name: "OnchainToken",
			call: func(c *OnchainClient) error {
				_, err := c.OnchainToken(ctx, "solana", "tokenAddr",
					WithInclude("top_pools"),
					WithIncludeComposition(true),
					WithIncludeInactiveSource(true),
				)
				return err
			},
			wantPath: "/api/v3/onchain/networks/solana/tokens/tokenAddr",
			wantQuery: url.Values{
				"include":                 {"top_pools"},
				"include_composition":     {"true"},
				"include_inactive_source": {"true"},
			},
		},
		{
			name: "OnchainTokensMulti",
			call: func(c *OnchainClient) error {
				_, err := c.OnchainTokensMulti(ctx, "solana", []string{"t1", "t2"}, WithInclude("top_pools"))
				return err
			},
			wantPath:  "/api/v3/onchain/networks/solana/tokens/multi/t1,t2",
			wantQuery: url.Values{"include": {"top_pools"}},
		},
		{
			name: "OnchainTokensAcrossNetworks",
			call: func(c *OnchainClient) error {
				_, err := c.OnchainTokensAcrossNetworks(ctx, []string{"solana:t1", "eth:0xt2"}, WithIncludeComposition(true))
				return err
			},
			wantPath:  "/api/v3/onchain/tokens/multi",
			wantQuery: url.Values{"tokens": {"solana:t1,eth:0xt2"}, "include_composition": {"true"}},
		},
		{
			name: "OnchainTokenInfo",
			call: func(c *OnchainClient) error {
				_, err := c.OnchainTokenInfo(ctx, "solana", "tokenAddr")
				return err
			},
			wantPath:  "/api/v3/onchain/networks/solana/tokens/tokenAddr/info",
			wantQuery: url.Values{},
		},
		{
			name: "OnchainTokensInfoRecentlyUpdated",
			call: func(c *OnchainClient) error {
				_, err := c.OnchainTokensInfoRecentlyUpdated(ctx, WithInclude("network"), WithNetwork("eth"))
				return err
			},
			wantPath:  "/api/v3/onchain/tokens/info_recently_updated",
			wantQuery: url.Values{"include": {"network"}, "network": {"eth"}},
		},
		{
			name: "OnchainPoolOHLCV",
			call: func(c *OnchainClient) error {
				_, err := c.OnchainPoolOHLCV(ctx, "eth", "0xpool", TimeframeMinute,
					WithAggregate("15"),
					WithBeforeTimestamp(1708850449),
					WithLimit(500),
					WithCurrency("token"),
					WithToken("quote"),
					WithIncludeEmptyIntervals(true),
				)
				return err
			},
			wantPath: "/api/v3/onchain/networks/eth/pools/0xpool/ohlcv/minute",
			wantQuery: url.Values{
				"aggregate":               {"15"},
				"before_timestamp":        {"1708850449"},
				"limit":                   {"500"},
				"currency":                {"token"},
				"token":                   {"quote"},
				"include_empty_intervals": {"true"},
			},
		},
		{
			name: "OnchainTokenOHLCV",
			call: func(c *OnchainClient) error {
				_, err := c.OnchainTokenOHLCV(ctx, "solana", "tokenAddr", TimeframeDay, WithLimit(10), WithIncludeInactiveSource(true))
				return err
			},
			wantPath:  "/api/v3/onchain/networks/solana/tokens/tokenAddr/ohlcv/day",
			wantQuery: url.Values{"limit": {"10"}, "include_inactive_source": {"true"}},
		},
		{
			name: "OnchainPoolTrades",
			call: func(c *OnchainClient) error {
				_, err := c.OnchainPoolTrades(ctx, "eth", "0xpool",
					WithTradeVolumeInUsdGreaterThan(1000),
					WithToken("base"),
					WithTradingPeriod("7d"),
					WithIncludeAnomalous(true),
					WithCursor("abc"),
					WithPerPage(100),
				)
				return err
			},
			wantPath: "/api/v3/onchain/networks/eth/pools/0xpool/trades",
			wantQuery: url.Values{
				"trade_volume_in_usd_greater_than": {"1000"},
				"token":                            {"base"},
				"trading_period":                   {"7d"},
				"include_anomalous":                {"true"},
				"cursor":                           {"abc"},
				"per_page":                         {"100"},
			},
		},
		{
			name: "OnchainPoolTradesRange",
			call: func(c *OnchainClient) error {
				_, err := c.OnchainPoolTradesRange(ctx, "eth", "0xpool", "2026-09-01", "2026-09-08", WithPerPage(50), WithToken("quote"))
				return err
			},
			wantPath: "/api/v3/onchain/networks/eth/pools/0xpool/trades/range",
			wantQuery: url.Values{
				"from":     {"2026-09-01"},
				"to":       {"2026-09-08"},
				"per_page": {"50"},
				"token":    {"quote"},
			},
		},
		{
			name: "OnchainPoolLiquidityEvents",
			call: func(c *OnchainClient) error {
				_, err := c.OnchainPoolLiquidityEvents(ctx, "solana", "poolAddr",
					WithKind("add"),
					WithVolumeInUsdGreaterThan(5.5),
					WithCursor("next"),
					WithPerPage(50),
				)
				return err
			},
			wantPath: "/api/v3/onchain/networks/solana/pools/poolAddr/liquidity_events",
			wantQuery: url.Values{
				"kind":                       {"add"},
				"volume_in_usd_greater_than": {"5.5"},
				"cursor":                     {"next"},
				"per_page":                   {"50"},
			},
		},
		{
			name: "OnchainTokenTrades",
			call: func(c *OnchainClient) error {
				_, err := c.OnchainTokenTrades(ctx, "eth", "0xtoken", WithTradingPeriod("30d"), WithIncludeAnomalous(false))
				return err
			},
			wantPath:  "/api/v3/onchain/networks/eth/tokens/0xtoken/trades",
			wantQuery: url.Values{"trading_period": {"30d"}, "include_anomalous": {"false"}},
		},
		{
			name: "OnchainTokenTradesRange",
			call: func(c *OnchainClient) error {
				_, err := c.OnchainTokenTradesRange(ctx, "eth", "0xtoken", "1756684800", "1757289600", WithTradeVolumeInUsdGreaterThan(10))
				return err
			},
			wantPath: "/api/v3/onchain/networks/eth/tokens/0xtoken/trades/range",
			wantQuery: url.Values{
				"from":                             {"1756684800"},
				"to":                               {"1757289600"},
				"trade_volume_in_usd_greater_than": {"10"},
			},
		},
		{
			name: "OnchainTokenTopTraders",
			call: func(c *OnchainClient) error {
				_, err := c.OnchainTokenTopTraders(ctx, "solana", "tokenAddr",
					WithTraders("max"),
					WithSort("total_buy_usd_desc"),
					WithIncludeAddressLabel(true),
				)
				return err
			},
			wantPath: "/api/v3/onchain/networks/solana/tokens/tokenAddr/top_traders",
			wantQuery: url.Values{
				"traders":               {"max"},
				"sort":                  {"total_buy_usd_desc"},
				"include_address_label": {"true"},
			},
		},
		{
			name: "OnchainWalletBalances",
			call: func(c *OnchainClient) error {
				_, err := c.OnchainWalletBalances(ctx, "0xwallet", []string{"eth", "base"},
					WithSort("value_usd_asc"),
					WithTokenType("non_native"),
					WithValueUsdMin(1.5),
					WithReserveInUsdMin(1000),
					WithPage(2),
					WithPerPage(100),
				)
				return err
			},
			wantPath: "/api/v3/onchain/wallets/0xwallet/balances",
			wantQuery: url.Values{
				"networks":           {"eth,base"},
				"sort":               {"value_usd_asc"},
				"token_type":         {"non_native"},
				"value_usd_min":      {"1.5"},
				"reserve_in_usd_min": {"1000"},
				"page":               {"2"},
				"per_page":           {"100"},
			},
		},
		{
			name: "OnchainWalletTransfers",
			call: func(c *OnchainClient) error {
				_, err := c.OnchainWalletTransfers(ctx, "eth", "0xwallet",
					WithToken("0xtoken"),
					WithTimeRange("2026-09-01", "2026-09-08T12:00"),
					WithDirection("in"),
					WithCursor("c1"),
					WithPerPage(300),
				)
				return err
			},
			wantPath: "/api/v3/onchain/networks/eth/wallets/0xwallet/transfers",
			wantQuery: url.Values{
				"token":     {"0xtoken"},
				"from":      {"2026-09-01"},
				"to":        {"2026-09-08T12:00"},
				"direction": {"in"},
				"cursor":    {"c1"},
				"per_page":  {"300"},
			},
		},
		{
			name: "OnchainWalletTrades",
			call: func(c *OnchainClient) error {
				_, err := c.OnchainWalletTrades(ctx, "eth", "0xwallet",
					WithToken("0xtoken"),
					WithTimeRange("1756684800", "1757289600"),
					WithIncludeAnomalous(true),
					WithCursor("c2"),
					WithPerPage(10),
				)
				return err
			},
			wantPath: "/api/v3/onchain/networks/eth/wallets/0xwallet/trades",
			wantQuery: url.Values{
				"token":             {"0xtoken"},
				"from":              {"1756684800"},
				"to":                {"1757289600"},
				"include_anomalous": {"true"},
				"cursor":            {"c2"},
				"per_page":          {"10"},
			},
		},
		{
			name: "OnchainWalletPnl",
			call: func(c *OnchainClient) error {
				_, err := c.OnchainWalletPnl(ctx, "0xwallet", []string{"eth", "base", "arbitrum"},
					WithSort("unrealized_pnl_usd_desc"),
					WithPage(1),
					WithPerPage(25),
				)
				return err
			},
			wantPath: "/api/v3/onchain/wallets/0xwallet/pnl",
			wantQuery: url.Values{
				"networks": {"eth,base,arbitrum"},
				"sort":     {"unrealized_pnl_usd_desc"},
				"page":     {"1"},
				"per_page": {"25"},
			},
		},
		{
			name: "OnchainTokenTopHolders",
			call: func(c *OnchainClient) error {
				_, err := c.OnchainTokenTopHolders(ctx, "solana", "tokenAddr", WithHolders("40"), WithIncludePnlDetails(true))
				return err
			},
			wantPath:  "/api/v3/onchain/networks/solana/tokens/tokenAddr/top_holders",
			wantQuery: url.Values{"holders": {"40"}, "include_pnl_details": {"true"}},
		},
		{
			name: "OnchainTokenHoldersChart",
			call: func(c *OnchainClient) error {
				_, err := c.OnchainTokenHoldersChart(ctx, "solana", "tokenAddr", WithDays("30"))
				return err
			},
			wantPath:  "/api/v3/onchain/networks/solana/tokens/tokenAddr/holders_chart",
			wantQuery: url.Values{"days": {"30"}},
		},
		{
			name: "OnchainCategories",
			call: func(c *OnchainClient) error {
				_, err := c.OnchainCategories(ctx, WithPage(2), WithSort("h24_volume_usd_desc"))
				return err
			},
			wantPath:  "/api/v3/onchain/categories",
			wantQuery: url.Values{"page": {"2"}, "sort": {"h24_volume_usd_desc"}},
		},
		{
			name: "OnchainCategoryPools",
			call: func(c *OnchainClient) error {
				_, err := c.OnchainCategoryPools(ctx, "pump-fun",
					WithInclude("base_token", "dex"),
					WithPage(3),
					WithSort("h1_trending"),
				)
				return err
			},
			wantPath: "/api/v3/onchain/categories/pump-fun/pools",
			wantQuery: url.Values{
				"include": {"base_token,dex"},
				"page":    {"3"},
				"sort":    {"h1_trending"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			httpClient := &testClient{response: []byte(`{}`)}
			c := NewClient(httpClient, testBaseURL)

			if err := tt.call(c); err != nil {
				t.Fatalf("%s() error = %v", tt.name, err)
			}

			requestURL, err := url.Parse(httpClient.requestURL)
			if err != nil {
				t.Fatalf("url.Parse() error = %v", err)
			}
			if requestURL.Host != "api.coingecko.com" {
				t.Errorf("request host = %q, want api.coingecko.com", requestURL.Host)
			}
			if requestURL.Path != tt.wantPath {
				t.Errorf("request path = %q, want %q", requestURL.Path, tt.wantPath)
			}
			if got := requestURL.Query(); !reflect.DeepEqual(got, tt.wantQuery) {
				t.Errorf("request query = %v, want %v", got, tt.wantQuery)
			}
		})
	}
}

func TestOnchainClient_NoQueryString(t *testing.T) {
	httpClient := &testClient{response: []byte(`{}`)}
	c := NewClient(httpClient, testBaseURL)

	if _, err := c.OnchainTokenInfo(context.Background(), "eth", "0xtoken"); err != nil {
		t.Fatalf("OnchainTokenInfo() error = %v", err)
	}
	want := testBaseURL + "/onchain/networks/eth/tokens/0xtoken/info"
	if httpClient.requestURL != want {
		t.Fatalf("request URL = %q, want %q", httpClient.requestURL, want)
	}
}

func TestOnchainClient_PropagatesErrors(t *testing.T) {
	wantErr := errors.New("boom")
	c := NewClient(&testClient{err: wantErr}, testBaseURL)

	if _, err := c.OnchainNetworks(context.Background()); !errors.Is(err, wantErr) {
		t.Fatalf("OnchainNetworks() error = %v, want %v", err, wantErr)
	}

	c = NewClient(&testClient{response: []byte(`not json`)}, testBaseURL)
	if _, err := c.OnchainNetworks(context.Background()); err == nil {
		t.Fatal("OnchainNetworks() error = nil, want a decoding error")
	}
}

func TestOnchainClient_OnchainPoolDecodes(t *testing.T) {
	httpClient := &testClient{
		response: []byte(`{"data":{"id":"eth_0xpool","type":"pool","attributes":{"base_token_price_usd":"2084.57","base_token_price_native_currency":"1.0","quote_token_price_usd":"1.00","quote_token_price_native_currency":null,"base_token_price_quote_token":"2079.23","quote_token_price_base_token":"0.00048","address":"0xpool","name":"WETH / USDC 0.05%","pool_name":"WETH / USDC","pool_fee_percentage":"0.05","pool_created_at":"2021-12-29T12:35:14Z","fdv_usd":"4700091001.66","market_cap_usd":null,"price_change_percentage":{"m5":"0","h24":"-1.887"},"transactions":{"h24":{"buys":2436,"sells":2385,"buyers":863,"sellers":989}},"volume_usd":{"h24":"122795216.58"},"net_buy_volume_usd":{"h24":"-1000"},"reserve_in_usd":"101050763.50","locked_liquidity_percentage":"0.0","sentiment_vote_positive_percentage":75.5,"community_sus_report":0},"relationships":{"base_token":{"data":{"id":"eth_0xweth","type":"token"}},"dex":{"data":{"id":"uniswap_v3","type":"dex"}}}},"included":[{"id":"eth_0xweth","type":"token","attributes":{"address":"0xweth","name":"Wrapped Ether","symbol":"WETH","decimals":18,"image_url":null,"coingecko_coin_id":"weth"}}]}`),
	}
	c := NewClient(httpClient, testBaseURL)

	got, err := c.OnchainPool(context.Background(), "eth", "0xpool")
	if err != nil {
		t.Fatalf("OnchainPool() error = %v", err)
	}

	attrs := got.Data.Attributes
	if attrs.PoolName != "WETH / USDC" {
		t.Errorf("PoolName = %q, want WETH / USDC", attrs.PoolName)
	}
	if attrs.MarketCapUsd != nil {
		t.Errorf("MarketCapUsd = %v, want nil", *attrs.MarketCapUsd)
	}
	if attrs.QuoteTokenPriceNativeCurrency != nil {
		t.Errorf("QuoteTokenPriceNativeCurrency = %v, want nil", *attrs.QuoteTokenPriceNativeCurrency)
	}
	if attrs.FdvUsd == nil || *attrs.FdvUsd != "4700091001.66" {
		t.Errorf("FdvUsd = %v, want 4700091001.66", attrs.FdvUsd)
	}
	if attrs.Transactions.H24.Buyers != 863 {
		t.Errorf("Transactions.H24.Buyers = %d, want 863", attrs.Transactions.H24.Buyers)
	}
	if attrs.PriceChangePercentage.H24 != "-1.887" {
		t.Errorf("PriceChangePercentage.H24 = %q, want -1.887", attrs.PriceChangePercentage.H24)
	}
	if attrs.NetBuyVolumeUsd == nil || attrs.NetBuyVolumeUsd.H24 != "-1000" {
		t.Errorf("NetBuyVolumeUsd = %v, want h24 -1000", attrs.NetBuyVolumeUsd)
	}
	if attrs.BuyVolumeUsd != nil {
		t.Errorf("BuyVolumeUsd = %v, want nil", attrs.BuyVolumeUsd)
	}
	if attrs.SentimentVotePositivePercentage == nil || *attrs.SentimentVotePositivePercentage != 75.5 {
		t.Errorf("SentimentVotePositivePercentage = %v, want 75.5", attrs.SentimentVotePositivePercentage)
	}
	if attrs.SentimentVoteNegativePercentage != nil {
		t.Errorf("SentimentVoteNegativePercentage = %v, want nil", *attrs.SentimentVoteNegativePercentage)
	}
	if attrs.CommunitySusReport == nil || *attrs.CommunitySusReport != 0 {
		t.Errorf("CommunitySusReport = %v, want 0", attrs.CommunitySusReport)
	}

	rel := got.Data.Relationships
	if rel.BaseToken.Data == nil || rel.BaseToken.Data.ID != "eth_0xweth" {
		t.Errorf("BaseToken = %+v, want eth_0xweth", rel.BaseToken.Data)
	}
	if rel.QuoteToken.Data != nil {
		t.Errorf("QuoteToken = %+v, want nil", rel.QuoteToken.Data)
	}
	if len(got.Included) != 1 || got.Included[0].Attributes.Symbol != "WETH" || got.Included[0].Attributes.Decimals != 18 {
		t.Errorf("Included = %+v, want the WETH token", got.Included)
	}
}

func TestOnchainClient_OnchainTokenInfoDecodes(t *testing.T) {
	httpClient := &testClient{
		response: []byte(`{"data":{"id":"solana_abc","type":"token","attributes":{"address":"abc","name":"Pippin","symbol":"pippin","decimals":6,"image_url":"https://img","image":{"thumb":"t","small":"s","large":"l"},"coingecko_coin_id":"pippin","websites":["https://pippin.example"],"discord_url":null,"twitter_handle":"pippin","description":null,"gt_score":92.5,"gt_score_details":{"pool":77.1,"holders":81.25},"gt_verified":true,"categories":["Pump Fun"],"gt_category_ids":["pump-fun"],"holders":{"count":19901,"distribution_percentage":{"top_10":"32.95","11_20":"7.14"},"last_updated":"2026-11-01T00:00:00Z"},"mint_authority":"no","freeze_authority":null,"is_honeypot":"unknown","is_nsfw":false,"developer_address":null,"developer_holding_percentage":"10.72"}}}`),
	}
	c := NewClient(httpClient, testBaseURL)

	got, err := c.OnchainTokenInfo(context.Background(), "solana", "abc")
	if err != nil {
		t.Fatalf("OnchainTokenInfo() error = %v", err)
	}

	attrs := got.Data.Attributes
	if attrs.IsHoneypot != types.HoneypotStatusUnknown {
		t.Errorf("IsHoneypot = %q, want unknown", attrs.IsHoneypot)
	}
	if attrs.GtScore == nil || *attrs.GtScore != 92.5 {
		t.Errorf("GtScore = %v, want 92.5", attrs.GtScore)
	}
	if attrs.GtScoreDetails == nil || attrs.GtScoreDetails.Holders != 81.25 {
		t.Errorf("GtScoreDetails = %+v, want holders 81.25", attrs.GtScoreDetails)
	}
	if attrs.Holders == nil || attrs.Holders.Count != 19901 || attrs.Holders.DistributionPercentage["top_10"] != "32.95" {
		t.Errorf("Holders = %+v, want count 19901 and top_10 32.95", attrs.Holders)
	}
	if attrs.Image == nil || attrs.Image.Large != "l" {
		t.Errorf("Image = %+v, want large l", attrs.Image)
	}
	if attrs.DiscordURL != nil || attrs.FreezeAuthority != nil {
		t.Errorf("DiscordURL, FreezeAuthority = %v, %v, want nil", attrs.DiscordURL, attrs.FreezeAuthority)
	}
}

func TestOnchainClient_OnchainPoolOHLCVDecodes(t *testing.T) {
	httpClient := &testClient{
		response: []byte(`{"data":{"id":"x","type":"ohlcv_request_response","attributes":{"ohlcv_list":[[1779926400,1.002,1.0025,0.9859,1.0002,3481.68]]}},"meta":{"base":{"name":"USD Coin","symbol":"USDC","coingecko_coin_id":"usd-coin","address":"0xusdc"},"quote":{"name":"Tether","symbol":"USDT","coingecko_coin_id":null,"address":"0xusdt"}}}`),
	}
	c := NewClient(httpClient, testBaseURL)

	got, err := c.OnchainPoolOHLCV(context.Background(), "eth", "0xpool", TimeframeDay)
	if err != nil {
		t.Fatalf("OnchainPoolOHLCV() error = %v", err)
	}

	candles := got.Data.Attributes.OhlcvList
	if len(candles) != 1 || len(candles[0]) != 6 || candles[0][0] != 1779926400 || candles[0][5] != 3481.68 {
		t.Fatalf("OhlcvList = %v, want one [timestamp, o, h, l, c, v] candle", candles)
	}
	if got.Meta.Base == nil || got.Meta.Base.Symbol != "USDC" {
		t.Errorf("Meta.Base = %+v, want USDC", got.Meta.Base)
	}
	if got.Meta.Quote == nil || got.Meta.Quote.CoingeckoCoinID != nil {
		t.Errorf("Meta.Quote = %+v, want a nil coingecko id", got.Meta.Quote)
	}
}

func TestOnchainClient_OnchainPoolTradesDecodes(t *testing.T) {
	httpClient := &testClient{
		response: []byte(`{"data":[{"id":"eth_1_0xhash_0","type":"trade","attributes":{"block_number":24000000,"tx_hash":"0xhash","tx_from_address":"0xfrom","from_token_amount":"1.5","to_token_amount":"3000","price_from_in_currency_token":"1","price_to_in_currency_token":"0.0005","price_from_in_usd":"2000","price_to_in_usd":"1","block_timestamp":"2026-11-01T00:00:00Z","kind":"sell","volume_in_usd":"3000","from_token_address":"0xweth","to_token_address":"0xusdc","is_anomalous":true}}],"meta":{"next_cursor":"cursor-2"}}`),
	}
	c := NewClient(httpClient, testBaseURL)

	got, err := c.OnchainPoolTrades(context.Background(), "eth", "0xpool")
	if err != nil {
		t.Fatalf("OnchainPoolTrades() error = %v", err)
	}
	if len(got.Data) != 1 {
		t.Fatalf("OnchainPoolTrades() returned %d trades, want 1", len(got.Data))
	}
	trade := got.Data[0].Attributes
	if trade.BlockNumber != 24000000 || trade.Kind != "sell" || !trade.IsAnomalous {
		t.Errorf("trade = %+v, want block 24000000, kind sell, anomalous", trade)
	}
	if got.Meta.NextCursor == nil || *got.Meta.NextCursor != "cursor-2" {
		t.Errorf("Meta.NextCursor = %v, want cursor-2", got.Meta.NextCursor)
	}
}

func TestOnchainClient_OnchainTokenHoldersChartDecodes(t *testing.T) {
	httpClient := &testClient{
		response: []byte(`{"data":{"id":"x","type":"token_holders_chart","attributes":{"token_holders_list":[["2026-04-28T00:00:00.000Z",52790],["2026-04-29T00:00:00.000Z",52865]]}},"meta":{"token":{"name":"Pippin","symbol":"pippin","coingecko_coin_id":"pippin","address":"abc"}}}`),
	}
	c := NewClient(httpClient, testBaseURL)

	got, err := c.OnchainTokenHoldersChart(context.Background(), "solana", "abc")
	if err != nil {
		t.Fatalf("OnchainTokenHoldersChart() error = %v", err)
	}

	want := []types.HoldersCountPoint{
		{Timestamp: "2026-04-28T00:00:00.000Z", Count: 52790},
		{Timestamp: "2026-04-29T00:00:00.000Z", Count: 52865},
	}
	if !reflect.DeepEqual(got.Data.Attributes.TokenHoldersList, want) {
		t.Errorf("TokenHoldersList = %+v, want %+v", got.Data.Attributes.TokenHoldersList, want)
	}
	if got.Meta.Token == nil || got.Meta.Token.Symbol != "pippin" {
		t.Errorf("Meta.Token = %+v, want pippin", got.Meta.Token)
	}
}

func TestOnchainClient_OnchainCategoriesDecodes(t *testing.T) {
	httpClient := &testClient{
		response: []byte(`{"data":[{"id":"ape","type":"category","attributes":{"name":"Ape","description":"Tokens related to the great apes ","volume_change_percentage":{"h1":"1527.94","h6":"9972.78","h12":"5575.81","h24":"3266.85"},"reserve_in_usd":"22471204.46","fdv_usd":"16309303406314.87","h24_volume_usd":"26749165.82","h24_tx_count":103967}}]}`),
	}
	c := NewClient(httpClient, testBaseURL)

	got, err := c.OnchainCategories(context.Background())
	if err != nil {
		t.Fatalf("OnchainCategories() error = %v", err)
	}
	if len(got.Data) != 1 {
		t.Fatalf("len(Data) = %d, want 1", len(got.Data))
	}

	category := got.Data[0]
	if category.ID != "ape" || category.Attributes.Name != "Ape" {
		t.Errorf("category = %+v, want ape", category)
	}
	if category.Attributes.VolumeChangePercentage.H12 != "5575.81" {
		t.Errorf("VolumeChangePercentage.H12 = %q, want 5575.81", category.Attributes.VolumeChangePercentage.H12)
	}
	if category.Attributes.H24TxCount != 103967 {
		t.Errorf("H24TxCount = %d, want 103967", category.Attributes.H24TxCount)
	}
}

func TestOnchainClient_OnchainCategoryPoolsDecodes(t *testing.T) {
	httpClient := &testClient{
		response: []byte(`{"data":[{"id":"solana_pool","type":"pool","attributes":{"base_token_price_usd":"0.0000013","base_token_price_native_currency":"0.0000000176","quote_token_price_usd":"80.81","quote_token_price_native_currency":"1.0","base_token_price_quote_token":"0.0000000176","quote_token_price_base_token":"56787660.73","address":"pool","name":"69 / SOL","pool_created_at":"2026-05-28T04:58:01Z","fdv_usd":"5325.9944","market_cap_usd":null,"price_change_percentage":{"m5":"2.451","m15":"2.451","m30":"2.451","h1":"2.451","h6":"2.451","h24":"2.451"},"reserve_in_usd":"1123.21","h24_volume_usd":"4.1209741111","h24_tx_count":2},"relationships":{"base_token":{"data":{"id":"solana_base","type":"token"}},"dex":{"data":{"id":"pump-fun","type":"dex"}}}}],"included":[{"id":"solana","type":"network","attributes":{"name":"Solana","coingecko_asset_platform_id":"solana"}}]}`),
	}
	c := NewClient(httpClient, testBaseURL)

	got, err := c.OnchainCategoryPools(context.Background(), "pump-fun")
	if err != nil {
		t.Fatalf("OnchainCategoryPools() error = %v", err)
	}
	if len(got.Data) != 1 {
		t.Fatalf("len(Data) = %d, want 1", len(got.Data))
	}

	attrs := got.Data[0].Attributes
	if attrs.H24VolumeUsd != "4.1209741111" || attrs.H24TxCount != 2 {
		t.Errorf("H24VolumeUsd, H24TxCount = %q, %d, want 4.1209741111, 2", attrs.H24VolumeUsd, attrs.H24TxCount)
	}
	if attrs.PriceChangePercentage.M30 != "2.451" {
		t.Errorf("PriceChangePercentage.M30 = %q, want 2.451", attrs.PriceChangePercentage.M30)
	}
	if attrs.MarketCapUsd != nil {
		t.Errorf("MarketCapUsd = %v, want nil", *attrs.MarketCapUsd)
	}
	if got.Data[0].Relationships.Dex.Data == nil || got.Data[0].Relationships.Dex.Data.ID != "pump-fun" {
		t.Errorf("Dex = %+v, want pump-fun", got.Data[0].Relationships.Dex.Data)
	}
	if len(got.Included) != 1 || got.Included[0].Attributes.CoingeckoAssetPlatformID != "solana" {
		t.Errorf("Included = %+v, want the solana network", got.Included)
	}
}
