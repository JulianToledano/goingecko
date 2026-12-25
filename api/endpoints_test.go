package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"testing"

	"github.com/JulianToledano/goingecko/v3/api/assetPlatforms"
	"github.com/JulianToledano/goingecko/v3/api/categories"
	"github.com/JulianToledano/goingecko/v3/api/coins"
	"github.com/JulianToledano/goingecko/v3/api/contract"
	"github.com/JulianToledano/goingecko/v3/api/derivatives"
	"github.com/JulianToledano/goingecko/v3/api/exchanges"
	"github.com/JulianToledano/goingecko/v3/api/global"
	"github.com/JulianToledano/goingecko/v3/api/nfts"
	"github.com/JulianToledano/goingecko/v3/api/simple"
	geckohttp "github.com/JulianToledano/goingecko/v3/http"
)

const chartResponse = `{"prices":[[1711843200000,69702.5]],"market_caps":[[1711843200000,10.5]],"total_volumes":[[1711843200000,1.5]]}`

// endpointTests has a case per endpoint, named after its method. The onchain and public treasury
// endpoints are tested in their own packages.
var endpointTests = []struct {
	name string
	call func(ctx context.Context, c *Client) (any, error)
	// wantURL is relative to the base URL
	wantURL string
	// response is a sample of the endpoint's response, all its fields must be decoded
	response string
}{
	{
		name: "Ping",
		call: func(ctx context.Context, c *Client) (any, error) {
			return c.Ping(ctx)
		},
		wantURL:  "ping",
		response: `{"gecko_says":"(V3) To the Moon!"}`,
	},
	{
		name: "Key",
		call: func(ctx context.Context, c *Client) (any, error) {
			return c.Key(ctx)
		},
		wantURL:  "key",
		response: `{"plan":"Other","rate_limit_request_per_minute":1000,"monthly_call_credit":1000000,"current_total_monthly_calls":32,"current_remaining_monthly_calls":999968,"api_key_rate_limit_request_per_minute":1000,"api_key_monthly_call_credit":1000000,"api_key_current_total_monthly_calls":8}`,
	},
	{
		name: "SimplePrice",
		call: func(ctx context.Context, c *Client) (any, error) {
			return c.SimplePrice(ctx, "bitcoin,ethereum", "usd,eur", true,
				simple.WithIncludeMarketCapOption(true),
				simple.WithIncludeDayVolumeOption(true),
				simple.WithIncludeDayChangeOption(true),
				simple.WithIncludeLastTimeUpdatedAtOption(true),
				simple.WithPrecisionOption("2"),
			)
		},
		wantURL:  "simple/price?ids=bitcoin,ethereum&vs_currencies=usd,eur&include_market_cap=true&include_24hr_vol=true&include_24hr_change=true&include_last_updated_at=true&precision=2",
		response: `{"bitcoin":{"usd":67187.33,"usd_market_cap":1317802988326.25}}`,
	},
	{
		name: "SimpleTokenPrice",
		call: func(ctx context.Context, c *Client) (any, error) {
			return c.SimpleTokenPrice(ctx, "ethereum", "0xa", "usd", simple.WithPrecisionOption("2"))
		},
		wantURL:  "simple/token_price/ethereum?contract_addresses=0xa&vs_currencies=usd&precision=2",
		response: `{"0xa":{"usd":0.99}}`,
	},
	{
		name: "SimpleSupportedVsCurrency",
		call: func(ctx context.Context, c *Client) (any, error) {
			return c.SimpleSupportedVsCurrency(ctx)
		},
		wantURL:  "simple/supported_vs_currencies",
		response: `["btc","usd"]`,
	},
	{
		name: "CoinsList",
		call: func(ctx context.Context, c *Client) (any, error) {
			return c.CoinsList(ctx, coins.WithIncludePlatform(true), coins.WithStatus("active"))
		},
		wantURL:  "coins/list?include_platform=true&status=active",
		response: `[{"id":"usd-coin","symbol":"usdc","name":"USDC","platforms":{"ethereum":"0xa"}}]`,
	},
	{
		name: "CoinsListNew",
		call: func(ctx context.Context, c *Client) (any, error) {
			return c.CoinsListNew(ctx)
		},
		wantURL:  "coins/list/new",
		response: `[{"id":"new","symbol":"new","name":"New","activated_at":1712563485}]`,
	},
	{
		name: "CoinsTopGainersLosers",
		call: func(ctx context.Context, c *Client) (any, error) {
			return c.CoinsTopGainersLosers(ctx, "usd",
				coins.WithTopGainersLosersDuration("7d"),
				coins.WithTopGainersLosersPriceChangePercentage([]string{"1h", "24h"}),
				coins.WithTopCoins("300"),
			)
		},
		wantURL:  "coins/top_gainers_losers?vs_currency=usd&duration=7d&price_change_percentage=1h,24h&top_coins=300",
		response: `{"top_gainers":[{"id":"a","symbol":"a","name":"A"}],"top_losers":[{"id":"b","symbol":"b","name":"B"}]}`,
	},
	{
		name: "CoinsMarket",
		call: func(ctx context.Context, c *Client) (any, error) {
			return c.CoinsMarket(ctx, "usd",
				coins.WithIDs([]string{"ethereum", "solana"}),
				coins.WithCategory("layer-1"),
				coins.WithOrder("volume_desc"),
				coins.WithPerPage(50),
				coins.WithPage(2),
				coins.WithSparkline(true),
				coins.WithPriceChangePercentage([]string{"1h", "24h"}),
			)
		},
		wantURL:  "coins/markets?vs_currency=usd&ids=ethereum,solana&category=layer-1&order=volume_desc&per_page=50&page=2&sparkline=true&price_change_percentage=1h,24h",
		response: `[{"id":"ethereum","current_price":3500.5,"market_cap_rank":2,"sparkline_in_7d":{"price":[1.5,2]}}]`,
	},
	{
		name: "CoinsId",
		call: func(ctx context.Context, c *Client) (any, error) {
			return c.CoinsId(ctx, "ethereum",
				coins.WithLocalization(true),
				coins.WithTickers(false),
				coins.WithMarketData(true),
				coins.WithCommunityData(false),
				coins.WithDeveloperData(true),
				coins.WithCoinSparkline(true),
			)
		},
		wantURL:  "coins/ethereum?localization=true&tickers=false&market_data=true&community_data=false&developer_data=true&sparkline=true",
		response: `{"id":"ethereum","market_cap_rank":2,"market_data":{"current_price":{"usd":3500.5}},"tickers":[{"base":"ETH","last":3500.5}]}`,
	},
	{
		name: "CoinsIdTickers",
		call: func(ctx context.Context, c *Client) (any, error) {
			return c.CoinsIdTickers(ctx, "ethereum",
				coins.WithExchangeId("binance,kraken"),
				coins.WithIncludeExchangeLogo(true),
				coins.WithIdTickersPage(2),
				coins.WithIdTickersOrder("volume_desc"),
				coins.WithDepth("true"),
			)
		},
		wantURL:  "coins/ethereum/tickers?exchange_ids=binance,kraken&include_exchange_logo=true&page=2&order=volume_desc&depth=true",
		response: `{"name":"Ethereum","tickers":[{"base":"ETH","cost_to_move_up_usd":10.5}]}`,
	},
	{
		name: "CoinsIdHistory",
		call: func(ctx context.Context, c *Client) (any, error) {
			return c.CoinsIdHistory(ctx, "ethereum", "30-12-2025",
				coins.WithLocalizationIdHistoryOption(false),
			)
		},
		wantURL:  "coins/ethereum/history?date=30-12-2025&localization=false",
		response: `{"id":"ethereum","market_data":{"current_price":{"usd":3500.5}}}`,
	},
	{
		name: "CoinsIdMarketChart",
		call: func(ctx context.Context, c *Client) (any, error) {
			return c.CoinsIdMarketChart(ctx, "ethereum", "usd", "30",
				coins.WithIntervalIdMarketChart("daily"),
				coins.WithPrecisionIdMarketChart("2"),
			)
		},
		wantURL:  "coins/ethereum/market_chart?vs_currency=usd&days=30&interval=daily&precision=2",
		response: chartResponse,
	},
	{
		name: "CoinsIdMarketChartRange",
		call: func(ctx context.Context, c *Client) (any, error) {
			return c.CoinsIdMarketChartRange(ctx, "ethereum", "usd", "1", "2",
				coins.WithIntervalIdMarketChartRange("daily"),
				coins.WithPrecisionIdMarketChartRange("2"),
			)
		},
		wantURL:  "coins/ethereum/market_chart/range?vs_currency=usd&from=1&to=2&interval=daily&precision=2",
		response: chartResponse,
	},
	{
		name: "CoinsOhlc",
		call: func(ctx context.Context, c *Client) (any, error) {
			return c.CoinsOhlc(ctx, "ethereum", "usd", "30",
				coins.WithOhlcIntervalOption("daily"),
				coins.WithOhlcPrecisionOption("2"),
			)
		},
		wantURL:  "coins/ethereum/ohlc?vs_currency=usd&days=30&interval=daily&precision=2",
		response: `[[1709395200000,1.5,2,1,1.75]]`,
	},
	{
		name: "CoinsOhlcRange",
		call: func(ctx context.Context, c *Client) (any, error) {
			return c.CoinsOhlcRange(ctx, "ethereum", "usd", "1", "2", "daily")
		},
		wantURL:  "coins/ethereum/ohlc/range?vs_currency=usd&from=1&to=2&interval=daily",
		response: `[[1709395200000,1.5,2,1,1.75]]`,
	},
	{
		name: "CoinsIdSupplyBreakdown",
		call: func(ctx context.Context, c *Client) (any, error) {
			return c.CoinsIdSupplyBreakdown(ctx, "uniswap")
		},
		wantURL:  "coins/uniswap/supply_breakdown",
		response: `{"id":"uniswap","supply_data":{"total_supply":1000.5},"non_circulating_wallets":[{"address":"0xa","balance":10.5}]}`,
	},
	{
		name: "CoinsIdCirculatingSupplyChart",
		call: func(ctx context.Context, c *Client) (any, error) {
			return c.CoinsIdCirculatingSupplyChart(ctx, "ethereum", "30",
				coins.WithIntervalIdCirculatingSupplyChart("daily"),
			)
		},
		wantURL:  "coins/ethereum/circulating_supply_chart?days=30&interval=daily",
		response: `{"circulating_supply":[[1712448000000,"120.5"]]}`,
	},
	{
		name: "CoinsIdCirculatingSupplyChartRange",
		call: func(ctx context.Context, c *Client) (any, error) {
			return c.CoinsIdCirculatingSupplyChartRange(ctx, "ethereum", "1", "2")
		},
		wantURL:  "coins/ethereum/circulating_supply_chart/range?from=1&to=2",
		response: `{"circulating_supply":[[1712448000000,"120.5"]]}`,
	},
	{
		name: "CoinsIdTotalSupplyChart",
		call: func(ctx context.Context, c *Client) (any, error) {
			return c.CoinsIdTotalSupplyChart(ctx, "ethereum", "30", coins.WithIntervalIdTotalSupplyChart("daily"))
		},
		wantURL:  "coins/ethereum/total_supply_chart?days=30&interval=daily",
		response: `{"total_supply":[[1712448000000,"120.5"]]}`,
	},
	{
		name: "CoinsIdTotalSupplyChartRange",
		call: func(ctx context.Context, c *Client) (any, error) {
			return c.CoinsIdTotalSupplyChartRange(ctx, "ethereum", "1", "2")
		},
		wantURL:  "coins/ethereum/total_supply_chart/range?from=1&to=2",
		response: `{"total_supply":[[1712448000000,"120.5"]]}`,
	},
	{
		name: "ContractInfo",
		call: func(ctx context.Context, c *Client) (any, error) {
			return c.ContractInfo(ctx, "ethereum", "0xa")
		},
		wantURL:  "coins/ethereum/contract/0xa",
		response: `{"id":"usd-coin","symbol":"usdc","name":"USDC"}`,
	},
	{
		name: "ContractMarketChart",
		call: func(ctx context.Context, c *Client) (any, error) {
			return c.ContractMarketChart(ctx, "ethereum", "0xa", "usd", "30",
				contract.WithIntervalOption("daily"),
				contract.WithPrecisionOption("2"),
			)
		},
		wantURL:  "coins/ethereum/contract/0xa/market_chart?vs_currency=usd&days=30&interval=daily&precision=2",
		response: chartResponse,
	},
	{
		name: "ContractMarketChartRange",
		call: func(ctx context.Context, c *Client) (any, error) {
			return c.ContractMarketChartRange(ctx, "ethereum", "0xa", "usd", "1", "2",
				contract.WithIntervalOption("daily"),
				contract.WithPrecisionOption("2"),
			)
		},
		wantURL:  "coins/ethereum/contract/0xa/market_chart/range?vs_currency=usd&from=1&to=2&interval=daily&precision=2",
		response: chartResponse,
	},
	{
		name: "AssetPlatforms",
		call: func(ctx context.Context, c *Client) (any, error) {
			return c.AssetPlatforms(ctx, assetPlatforms.WithFilter("nft"))
		},
		wantURL:  "asset_platforms?filter=nft",
		response: `[{"id":"ethereum","name":"Ethereum"}]`,
	},
	{
		name: "CategoriesList",
		call: func(ctx context.Context, c *Client) (any, error) {
			return c.CategoriesList(ctx)
		},
		wantURL:  "coins/categories/list",
		response: `[{"category_id":"layer-1","name":"Layer 1"}]`,
	},
	{
		name: "Categories",
		call: func(ctx context.Context, c *Client) (any, error) {
			return c.Categories(ctx, categories.WithOrderOption("market_cap_desc"))
		},
		wantURL:  "coins/categories?order=market_cap_desc",
		response: `[{"id":"layer-1","name":"Layer 1","market_cap":10.5,"top_3_coins_id":["bitcoin"]}]`,
	},
	{
		name: "Exchanges",
		call: func(ctx context.Context, c *Client) (any, error) {
			return c.Exchanges(ctx,
				exchanges.WithPerPageExchagesOption(50),
				exchanges.WithPageExchagesOption(2),
			)
		},
		wantURL:  "exchanges?per_page=50&page=2",
		response: `[{"id":"binance","name":"Binance","trade_volume_24h_btc":10.5}]`,
	},
	{
		name: "ExchangesList",
		call: func(ctx context.Context, c *Client) (any, error) {
			return c.ExchangesList(ctx, exchanges.WithStatus("inactive"))
		},
		wantURL:  "exchanges/list?status=inactive",
		response: `[{"id":"binance","name":"Binance"}]`,
	},
	{
		name: "ExchangesId",
		call: func(ctx context.Context, c *Client) (any, error) {
			return c.ExchangesId(ctx, "binance")
		},
		wantURL:  "exchanges/binance",
		response: `{"name":"Binance","coins":10,"tickers":[{"base":"BTC","volume":10.5}]}`,
	},
	{
		name: "ExchangesIdTickers",
		call: func(ctx context.Context, c *Client) (any, error) {
			return c.ExchangesIdTickers(ctx, "binance",
				exchanges.WithCoinIdsTickers([]string{"bitcoin", "ethereum"}),
				exchanges.WithIncludeExchangeLogoTickers(true),
				exchanges.WithPageTickers(2),
				exchanges.WithDepthTickers(true),
				exchanges.WithOrderTickers("volume_desc"),
			)
		},
		wantURL:  "exchanges/binance/tickers?coin_ids=bitcoin,ethereum&include_exchange_logo=true&page=2&depth=true&order=volume_desc",
		response: `{"name":"Binance","tickers":[{"base":"BTC","volume":10.5}]}`,
	},
	{
		name: "ExchangesIdVolumeChart",
		call: func(ctx context.Context, c *Client) (any, error) {
			return c.ExchangesIdVolumeChart(ctx, "binance", "7")
		},
		wantURL:  "exchanges/binance/volume_chart?days=7",
		response: `[[1711792200000,"306800.5"]]`,
	},
	{
		name: "ExchangesIdVolumeChartRange",
		call: func(ctx context.Context, c *Client) (any, error) {
			return c.ExchangesIdVolumeChartRange(ctx, "binance", "1", "2")
		},
		wantURL:  "exchanges/binance/volume_chart/range?from=1&to=2",
		response: `[[1711792200000,"306800.5"]]`,
	},
	{
		name: "Derivatives",
		call: func(ctx context.Context, c *Client) (any, error) {
			return c.Derivatives(ctx)
		},
		wantURL:  "derivatives",
		response: `[{"market":"Binance","symbol":"BTCUSDT","index_id":"BTC"}]`,
	},
	{
		name: "DerivativesExchanges",
		call: func(ctx context.Context, c *Client) (any, error) {
			return c.DerivativesExchanges(ctx,
				derivatives.WithOrderDerivativesExchanges("name_asc"),
				derivatives.WithPerPageDerivativesExchanges(50),
				derivatives.WithPageDerivativesExchanges(2),
			)
		},
		wantURL:  "derivatives/exchanges?order=name_asc&per_page=50&page=2",
		response: `[{"id":"binance_futures","name":"Binance (Futures)","open_interest_btc":10.5}]`,
	},
	{
		name: "DerivativesExchangesId",
		call: func(ctx context.Context, c *Client) (any, error) {
			return c.DerivativesExchangesId(ctx, "binance_futures",
				derivatives.WithIncludeTickersExchangesById("all"),
			)
		},
		wantURL:  "derivatives/exchanges/binance_futures?include_tickers=all",
		response: `{"name":"Binance (Futures)","tickers":[{"symbol":"BTCUSDT"}]}`,
	},
	{
		name: "DerivativesExchangesList",
		call: func(ctx context.Context, c *Client) (any, error) {
			return c.DerivativesExchangesList(ctx)
		},
		wantURL:  "derivatives/exchanges/list",
		response: `[{"id":"binance_futures","name":"Binance (Futures)"}]`,
	},
	{
		name: "NftsList",
		call: func(ctx context.Context, c *Client) (any, error) {
			return c.NftsList(ctx,
				nfts.WithOrder("market_cap_usd_desc"),
				nfts.WithPerPage(50),
				nfts.WithPage(2),
			)
		},
		wantURL:  "nfts/list?order=market_cap_usd_desc&per_page=50&page=2",
		response: `[{"id":"pudgy-penguins","name":"Pudgy Penguins"}]`,
	},
	{
		name: "NftsId",
		call: func(ctx context.Context, c *Client) (any, error) {
			return c.NftsId(ctx, "pudgy-penguins")
		},
		wantURL:  "nfts/pudgy-penguins",
		response: `{"id":"pudgy-penguins","floor_price":{"usd":10.5}}`,
	},
	{
		name: "NftsContract",
		call: func(ctx context.Context, c *Client) (any, error) {
			return c.NftsContract(ctx, "ethereum", "0xa")
		},
		wantURL:  "nfts/ethereum/contract/0xa",
		response: `{"id":"pudgy-penguins","floor_price":{"usd":10.5}}`,
	},
	{
		name: "NftsMarkets",
		call: func(ctx context.Context, c *Client) (any, error) {
			return c.NftsMarkets(ctx,
				nfts.WithNftsMarketsAssetPlatformID("ethereum"),
				nfts.WithNftsMarketsOrder("market_cap_usd_desc"),
				nfts.WithNftsMarketsPerPage(50),
				nfts.WithNftsMarketsPage(2),
			)
		},
		wantURL:  "nfts/markets?asset_platform_id=ethereum&order=market_cap_usd_desc&per_page=50&page=2",
		response: `[{"id":"pudgy-penguins","floor_price":{"usd":10.5}}]`,
	},
	{
		name: "NftsIdMarketChart",
		call: func(ctx context.Context, c *Client) (any, error) {
			return c.NftsIdMarketChart(ctx, "pudgy-penguins", "30")
		},
		wantURL:  "nfts/pudgy-penguins/market_chart?days=30",
		response: `{"floor_price_usd":[[1626912000000,10.5]]}`,
	},
	{
		name: "NftsContractMarketChart",
		call: func(ctx context.Context, c *Client) (any, error) {
			return c.NftsContractMarketChart(ctx, "ethereum", "0xa", "30")
		},
		wantURL:  "nfts/ethereum/contract/0xa/market_chart?days=30",
		response: `{"floor_price_usd":[[1626912000000,10.5]]}`,
	},
	{
		name: "NftsIdTickers",
		call: func(ctx context.Context, c *Client) (any, error) {
			return c.NftsIdTickers(ctx, "pudgy-penguins")
		},
		wantURL:  "nfts/pudgy-penguins/tickers",
		response: `{"tickers":[{"nft_marketplace_id":"opensea"}]}`,
	},
	{
		name: "TokenListsAll",
		call: func(ctx context.Context, c *Client) (any, error) {
			return c.TokenListsAll(ctx, "ethereum")
		},
		wantURL:  "token_lists/ethereum/all.json",
		response: `{"name":"CoinGecko","tokens":[{"address":"0xa","decimals":18}]}`,
	},
	{
		name: "ExchangeRates",
		call: func(ctx context.Context, c *Client) (any, error) {
			return c.ExchangeRates(ctx)
		},
		wantURL:  "exchange_rates",
		response: `{"rates":{"usd":{"name":"US Dollar","value":67187.5}}}`,
	},
	{
		name: "Search",
		call: func(ctx context.Context, c *Client) (any, error) {
			return c.Search(ctx, "ethereum & co")
		},
		wantURL:  "search?query=ethereum+%26+co",
		response: `{"coins":[{"id":"ethereum","name":"Ethereum"}]}`,
	},
	{
		name: "Trending",
		call: func(ctx context.Context, c *Client) (any, error) {
			return c.Trending(ctx)
		},
		wantURL:  "search/trending",
		response: `{"coins":[{"item":{"id":"ethereum","name":"Ethereum"}}]}`,
	},
	{
		name: "Global",
		call: func(ctx context.Context, c *Client) (any, error) {
			return c.Global(ctx)
		},
		wantURL:  "global",
		response: `{"data":{"active_cryptocurrencies":13690}}`,
	},
	{
		name: "DecentralizedFinanceDEFI",
		call: func(ctx context.Context, c *Client) (any, error) {
			return c.DecentralizedFinanceDEFI(ctx)
		},
		wantURL:  "global/decentralized_finance_defi",
		response: `{"data":{"defi_market_cap":"105273842288.2"}}`,
	},
	{
		name: "GlobalMarketCapChart",
		call: func(ctx context.Context, c *Client) (any, error) {
			return c.GlobalMarketCapChart(ctx, "30", global.WithGlobalMarketCapChartVsCurrency("usd"))
		},
		wantURL:  "global/market_cap_chart?days=30&vs_currency=usd",
		response: `{"market_cap_chart":{"market_cap":[[1712448000000,10.5]],"volume":[[1712448000000,1.5]]}}`,
	},
}

// newTestServer answers every request with the status and body, and sends its URL to requests.
func newTestServer(t *testing.T, status int, body string) (client *Client, requests chan *url.URL) {
	t.Helper()
	requests = make(chan *url.URL, 10)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests <- r.URL
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(server.Close)
	return NewClient(geckohttp.NewClient(), server.URL), requests
}

func TestEndpoints(t *testing.T) {
	for _, tt := range endpointTests {
		t.Run(tt.name, func(t *testing.T) {
			client, requests := newTestServer(t, http.StatusOK, tt.response)
			got, err := tt.call(context.Background(), client)
			if err != nil {
				t.Fatal(err)
			}

			want, err := url.Parse("/" + tt.wantURL)
			if err != nil {
				t.Fatal(err)
			}
			request := <-requests
			if request.Path != want.Path {
				t.Errorf("request path = %s, want %s", request.Path, want.Path)
			}
			if !reflect.DeepEqual(request.Query(), want.Query()) {
				t.Errorf("request query = %v, want %v", request.Query(), want.Query())
			}

			encoded, err := json.Marshal(got)
			if err != nil {
				t.Fatal(err)
			}
			if !contains(decode(t, encoded), decode(t, []byte(tt.response))) {
				t.Errorf("decoded %s, want every field of %s", encoded, tt.response)
			}
		})
	}
}

func TestEndpointsReturnErrors(t *testing.T) {
	for _, tt := range endpointTests {
		t.Run(tt.name, func(t *testing.T) {
			client, _ := newTestServer(t, http.StatusNotFound, `{"error":"not found"}`)
			_, err := tt.call(context.Background(), client)
			var apiErr *geckohttp.APIError
			if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusNotFound {
				t.Errorf("got error %v, want a 404 APIError", err)
			}

			client, _ = newTestServer(t, http.StatusOK, "not json")
			_, err = tt.call(context.Background(), client)
			var syntaxErr *json.SyntaxError
			if !errors.As(err, &syntaxErr) {
				t.Errorf("got error %v, want a JSON syntax error", err)
			}
		})
	}
}

func TestExchangesIdVolumeChartRejectsInvalidDays(t *testing.T) {
	client, requests := newTestServer(t, http.StatusOK, "[]")
	if _, err := client.ExchangesIdVolumeChart(context.Background(), "binance", "2"); err == nil {
		t.Error("expected an error")
	}
	if len(requests) != 0 {
		t.Error("a request was sent")
	}
}

// TestEveryEndpointHasACase fails when a method of Client is missing from endpointTests.
func TestEveryEndpointHasACase(t *testing.T) {
	tested := map[string]bool{}
	for _, tt := range endpointTests {
		tested[tt.name] = true
	}

	contextType := reflect.TypeFor[context.Context]()
	clientType := reflect.TypeFor[*Client]()
	for i := range clientType.NumMethod() {
		method := clientType.Method(i)
		if method.Type.NumIn() < 2 || method.Type.In(1) != contextType || method.Name == "EntitiesList" ||
			strings.HasPrefix(method.Name, "Onchain") || strings.HasPrefix(method.Name, "PublicTreasury") {
			continue
		}
		if !tested[method.Name] {
			t.Errorf("%s has no case in endpointTests", method.Name)
		}
	}
}

func decode(t *testing.T, data []byte) any {
	t.Helper()
	var value any
	if err := json.Unmarshal(data, &value); err != nil {
		t.Fatal(err)
	}
	return value
}

// contains reports whether got has all the values of want. Objects may have more fields, and
// their names are matched like encoding/json does, ignoring case.
func contains(got, want any) bool {
	switch want := want.(type) {
	case map[string]any:
		object, ok := got.(map[string]any)
		if !ok {
			return false
		}
		fields := map[string]any{}
		for name, value := range object {
			fields[strings.ToLower(name)] = value
		}
		for name, value := range want {
			if field, ok := fields[strings.ToLower(name)]; !ok || !contains(field, value) {
				return false
			}
		}
		return true
	case []any:
		list, ok := got.([]any)
		if !ok || len(list) != len(want) {
			return false
		}
		for i := range want {
			if !contains(list[i], want[i]) {
				return false
			}
		}
		return true
	default:
		return reflect.DeepEqual(got, want)
	}
}
