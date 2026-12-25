# Goingecko

<p align="center">
    <img src="docs/images/goingecko_logo.png" alt="goingecko" height="200" />
</p> 

Goingecko is a Go client library for the CoinGecko API that provides easy access to cryptocurrency data. It supports both the public and Pro API endpoints, with features like rate limiting and automatic retries. The library is designed to be simple to use while providing comprehensive access to CoinGecko's cryptocurrency data services.

Key features:
- Support for both public and Pro API endpoints
- Separate WebSocket client for paid CoinGecko plans
- Rate limiting with configurable request limits
- Automatic retry with exponential backoff
- Comprehensive endpoint coverage
- Type-safe API responses
- Context support for request cancellation and timeouts


## Endpoints

### Simple Endpoints
| Endpoint                                                   |  Status | Function                  | Plan |
|------------------------------------------------------------|--|---------------------------|------|
| /ping                                                      | ✓ | Ping                      | 🦎 |
| /simple/price                                              | ✓ | SimplePrice               | 🦎 |
| /simple/token_price/{id}                                   | ✓ | SimpleTokenPrice          | 🦎 |
| /simple/supported_vs_currencies                            | ✓ | SimpleSupportedVsCurrency | 🦎 |

### Coins Endpoints
| Endpoint                                 |  Status | Function                | Plan |
|------------------------------------------|--|-------------------------|----|
| /coins/list                              | ✓ | CoinsList               | 🦎 |
| /coins/top_gainers_losers                | ✓ | CoinsTopGainersLosers   | 💼 |
| /coins/list/new                          | ✓ | CoinsListNew            | 💼 |
| /coins/markets                           | ✓ | CoinsMarket             | 🦎 |
| /coins/{id}                              | ✓ | CoinsId                 | 🦎 |
| /coins/{id}/tickers                      | ✓ | CoinsIdTickers          | 🦎 |
| /coins/{id}/history                      | ✓ | CoinsIdHistory          | 🦎 |
| /coins/{id}/market_chart                 | ✓ | CoinsIdMarketChart      | 🦎 |
| /coins/{id}/market_chart/range           | ✓ | CoinsIdMarketChartRange | 🦎 |
| /coins/{id}/ohlc                         | ✓ | CoinsOhlc               | 🦎 | 
| /coins/{id}/supply_breakdown             | ✓ | CoinsIdSupplyBreakdown  | 💼 |
| /coins/{id}/ohlc/range                   | ✓ | CoinsOhlcRange          | 💼 |
| /coins/{id}/circulating_supply_chart     | ✓ | CoinsIdCirculatingSupplyChart | 👑 |
| /coins/{id}/circulating_supply_chart/range | ✓ | CoinsIdCirculatingSupplyChartRange | 👑 |
| /coins/{id}/total_supply_chart           | ✓ | CoinsIdTotalSupplyChart | 👑 |
| /coins/{id}/total_supply_chart/range     | ✓ | CoinsIdTotalSupplyChartRange | 👑 |

### Contract Endpoints
| Endpoint                                                   |  Status | Function                  | Plan |
|------------------------------------------------------------|--|---------------------------|------|
| /coins/{id}/contract/{contract_address}                    | ✓ | ContractInfo              | 🦎 |
| /coins/{id}/contract/{contract_address}/market_chart/      | ✓ | ContractMarketChart       | 🦎 |
| /coins/{id}/contract/{contract_address}/market_chart/range | ✓ | ContractMarketChartRange  | 🦎 |

### Categories Endpoints
| Endpoint                                                   |  Status | Function                  | Plan |
|------------------------------------------------------------|--|---------------------------|------|
| /coins/categories/list                                     | ✓ | CategoriesList            | 🦎 |
| /coins/categories/                                         | ✓ | Categories                | 🦎 |

### Exchange Endpoints
| Endpoint                               |  Status | Function               | Plan |
|----------------------------------------|--|------------------------|------|
| /exchanges                             | ✓ | Exchanges              | 🦎 |
| /exchanges/list                        | ✓ | ExchangesList          | 🦎 |
| /exchanges/{id}                        | ✓ | ExchangesId            | 🦎 |
| /exchanges/{id}/tickers                | ✓ | ExchangesIdTickers     | 🦎 |
| /exchanges/{id}/volume_chart           | ✓ | ExchangesIdVolumeChart | 🦎 |
| /exchanges/{id}/volume_chart/range     | ✓ | ExchangesIdVolumeChartRange | 💼 |

### Derivatives Endpoints
| Endpoint                                                   |  Status | Function                  | Plan |
|------------------------------------------------------------|--|---------------------------|------|
| /derivatives                                               | ✓ | Derivatives               | 🦎 |
| /derivatives/exchanges                                     | ✓ | DerivativesExchanges      | 🦎 |
| /derivatives/exchanges/{id}                                | ✓ | DerivativesExchangesId    | 🦎 |
| /derivatives/exchanges/list                                | ✓ | DerivativesExchangesList  | 🦎 |

### NFT Endpoints
| Endpoint                                                       |  Status | Function     | Plan |
|----------------------------------------------------------------|--|--------------|------|
| /nfts/list                                                     | ✓ | NftsList     | 🦎 |
| /nfts/{id}                                                     | ✓ | NftsId       | 🦎 |
| /nfts/{asset_platform_id}/contract/{contract_address}          | ✓ | NftsContract | 🦎 |
| /nfts/markets                                                  | ✓ | NftsMarkets  | 💼 |
| /nfts/{id}/market_chart                                        | ✓ | NftsIdMarketChart | 💼 |
| /nfts/{asset_platform_id}/contract/{contract_address}/market_chart | ✓ | NftsContractMarketChart | 💼 |
| /nfts/{id}/tickers                                             | ✓ | NftsIdTickers | 💼 |

### Public Treasury Endpoints
| Endpoint                                                       |  Status | Function     | Plan |
|----------------------------------------------------------------|--|--------------|------|
| /entities/list                          | ✓ | EntitiesList             | 🦎 |
| /{entity}/public_treasury/{coin_id}      | ✓ | PublicTreasuryCoinIdByEntity | 🦎 |
| /public_treasury/{entity_id}             | ✓ | PublicTreasuryEntity     | 🦎 |
| /public_treasury/{entity_id}/{coin_id}/holding_chart | ✓ | PublicTreasuryHoldingChart | 🦎 |
| /public_treasury/{entity_id}/transaction_history | ✓ | PublicTreasuryTransactionHistory | 🦎 |

### Onchain DEX Endpoints (GeckoTerminal)

The onchain endpoints require an API key: 🦎 endpoints work with a free Demo key (`api.NewDemoApiClient`), the rest need a paid plan. Options live in the `api/onchain` package.

#### Onchain Price
| Endpoint                                                   |  Status | Function                  | Plan |
|------------------------------------------------------------|--|---------------------------|------|
| /onchain/simple/networks/{network}/token_price/{addresses} | ✓ | OnchainSimpleTokenPrice   | 🦎 |
| /onchain/simple/token_price/multi                          | ✓ | OnchainSimpleTokenPriceAcrossNetworks | 👑 |

#### Onchain Search & ID Map
| Endpoint                                                   |  Status | Function                  | Plan |
|------------------------------------------------------------|--|---------------------------|------|
| /onchain/search/pools                                      | ✓ | OnchainSearchPools        | 🦎 |
| /onchain/networks                                          | ✓ | OnchainNetworks           | 🦎 |
| /onchain/networks/{network}/dexes                          | ✓ | OnchainNetworkDexes       | 🦎 |

#### Onchain Pools
| Endpoint                                                   |  Status | Function                  | Plan |
|------------------------------------------------------------|--|---------------------------|------|
| /onchain/networks/{network}/pools/{address}                | ✓ | OnchainPool               | 🦎 |
| /onchain/networks/{network}/pools/multi/{addresses}        | ✓ | OnchainPoolsMulti         | 🦎 |
| /onchain/networks/{network}/pools/{pool_address}/info      | ✓ | OnchainPoolInfo           | 🦎 |
| /onchain/networks/{network}/pools                          | ✓ | OnchainNetworkPools       | 🦎 |
| /onchain/networks/{network}/dexes/{dex}/pools              | ✓ | OnchainDexPools           | 🦎 |
| /onchain/networks/{network}/tokens/{token_address}/pools   | ✓ | OnchainTokenPools         | 🦎 |
| /onchain/pools/megafilter                                  | ✓ | OnchainPoolsMegafilter    | 💼 |

#### Onchain New & Trending Pools
| Endpoint                                                   |  Status | Function                  | Plan |
|------------------------------------------------------------|--|---------------------------|------|
| /onchain/networks/new_pools                                | ✓ | OnchainNewPools           | 🦎 |
| /onchain/networks/{network}/new_pools                      | ✓ | OnchainNetworkNewPools    | 🦎 |
| /onchain/networks/trending_pools                           | ✓ | OnchainTrendingPools      | 🦎 |
| /onchain/networks/{network}/trending_pools                 | ✓ | OnchainNetworkTrendingPools | 🦎 |
| /onchain/pools/trending_search                             | ✓ | OnchainTrendingSearchPools | 💼 |

#### Onchain Tokens
| Endpoint                                                   |  Status | Function                  | Plan |
|------------------------------------------------------------|--|---------------------------|------|
| /onchain/networks/{network}/tokens/{address}               | ✓ | OnchainToken              | 🦎 |
| /onchain/networks/{network}/tokens/multi/{addresses}       | ✓ | OnchainTokensMulti        | 🦎 |
| /onchain/tokens/multi                                      | ✓ | OnchainTokensAcrossNetworks | 👑 |
| /onchain/networks/{network}/tokens/{address}/info          | ✓ | OnchainTokenInfo          | 🦎 |
| /onchain/tokens/info_recently_updated                      | ✓ | OnchainTokensInfoRecentlyUpdated | 🦎 |

#### Onchain Charts
| Endpoint                                                   |  Status | Function                  | Plan |
|------------------------------------------------------------|--|---------------------------|------|
| /onchain/networks/{network}/pools/{pool_address}/ohlcv/{timeframe}   | ✓ | OnchainPoolOHLCV  | 🦎 |
| /onchain/networks/{network}/tokens/{token_address}/ohlcv/{timeframe} | ✓ | OnchainTokenOHLCV | 💼 |

#### Onchain Trades & Liquidity Events
| Endpoint                                                   |  Status | Function                  | Plan |
|------------------------------------------------------------|--|---------------------------|------|
| /onchain/networks/{network}/pools/{pool_address}/trades    | ✓ | OnchainPoolTrades         | 🦎 |
| /onchain/networks/{network}/pools/{pool_address}/trades/range | ✓ | OnchainPoolTradesRange | 💼 |
| /onchain/networks/{network}/pools/{pool_address}/liquidity_events | ✓ | OnchainPoolLiquidityEvents | 💼 |
| /onchain/networks/{network}/tokens/{token_address}/trades  | ✓ | OnchainTokenTrades        | 💼 |
| /onchain/networks/{network}/tokens/{token_address}/trades/range | ✓ | OnchainTokenTradesRange | 💼 |
| /onchain/networks/{network}/tokens/{token_address}/top_traders | ✓ | OnchainTokenTopTraders | 💼 |

#### Onchain Wallets
| Endpoint                                                   |  Status | Function                  | Plan |
|------------------------------------------------------------|--|---------------------------|------|
| /onchain/wallets/{address}/balances                        | ✓ | OnchainWalletBalances     | 💼 |
| /onchain/networks/{network}/wallets/{address}/transfers    | ✓ | OnchainWalletTransfers    | 💼 |
| /onchain/networks/{network}/wallets/{address}/trades       | ✓ | OnchainWalletTrades       | 💼 |
| /onchain/wallets/{address}/pnl                             | ✓ | OnchainWalletPnl          | 💼 |

#### Onchain Holders
| Endpoint                                                   |  Status | Function                  | Plan |
|------------------------------------------------------------|--|---------------------------|------|
| /onchain/networks/{network}/tokens/{address}/top_holders   | ✓ | OnchainTokenTopHolders    | 💼 |
| /onchain/networks/{network}/tokens/{token_address}/holders_chart | ✓ | OnchainTokenHoldersChart | 💼 |

#### Onchain Categories
| Endpoint                                                   |  Status | Function                  | Plan |
|------------------------------------------------------------|--|---------------------------|------|
| /onchain/categories                                        | ✓ | OnchainCategories         | 💼 |
| /onchain/categories/{category_id}/pools                    | ✓ | OnchainCategoryPools      | 💼 |

### Other Endpoints
| Endpoint                                |  Status | Function                 | Plan |
|-----------------------------------------|--|--------------------------|----|
| /asset_platforms                        | ✓ | AssetPlatforms           | 🦎 |
| /token_lists/{asset_platform_id}/all.json | ✓ | TokenListsAll           | 🦎 |
| /key                                    | ✓ | Key                      | 💼 |
| /exchange_rates                         | ✓ | ExchangeRates            | 🦎 |
| /search                                 | ✓ | Search                   | 🦎 |
| /search/trending                        | ✓ | Trending                 | 🦎 |
| /global                                 | ✓ | Global                   | 🦎 |
| /global/decentralized_finance_defi      | ✓ | DecentralizedFinanceDEFI | 🦎 |
| /global/market_cap_chart                | ✓ | GlobalMarketCapChart     | 💼 |

#### Legend
* 🦎 - Free tier endpoints
* 💼 - Exclusive for Paid Plan subscribers (Analyst/Lite/Pro)
* 👑 - Exclusive for Enterprise Plan subscribers only

## Usage

```golang
package main

import (
	"context"
	"fmt"

	"github.com/JulianToledano/goingecko/v3/api"
	"github.com/JulianToledano/goingecko/v3/api/coins"
)

func main() {
	cgClient := api.NewDefaultClient()

	data, err := cgClient.CoinsId(context.Background(), "bitcoin", coins.WithTickers(false))
	if err != nil {
		panic(err)
	}
	fmt.Printf("Bitcoin price is: %f$", data.MarketData.CurrentPrice.Usd)
}
```

Check dir [examples](docs/examples) for more.

### Unknown values

CoinGecko returns `null` for the values it does not know, such as the price change of a new coin. They are decoded as
`0`, use `Has` with the JSON name of the field to tell them apart from an actual zero:

```golang
markets, err := cgClient.CoinsMarket(ctx, "usd")
// ...
if markets[0].Has("price_change_percentage_24h") {
	fmt.Println(markets[0].PriceChangePercentageDay)
}
```

`Market`, `MarketData` and `PriceRates` have this method. `SimplePrice` and `SimpleTokenPrice` leave unknown values out
of their maps: `price, ok := prices["bitcoin"]["usd"]`.

### Onchain DEX API

```golang
package main

import (
	"context"
	"fmt"
	"net/http"

	"github.com/JulianToledano/goingecko/v3/api"
	"github.com/JulianToledano/goingecko/v3/api/onchain"
)

func main() {
	cgClient := api.NewDemoApiClient("YOUR_DEMO_API_KEY", http.DefaultClient)

	pools, err := cgClient.OnchainNetworkTrendingPools(
		context.Background(),
		"eth",
		onchain.WithDuration("1h"),
		onchain.WithInclude("base_token", "quote_token"),
	)
	if err != nil {
		panic(err)
	}
	for _, pool := range pools.Data {
		fmt.Printf("%s: $%s\n", pool.Attributes.Name, pool.Attributes.BaseTokenPriceUsd)
	}
}
```


### WebSocket

```golang
package main

import (
	"context"
	"fmt"

	geckows "github.com/JulianToledano/goingecko/v3/websocket"
)

func main() {
	ctx := context.Background()

	client := geckows.NewClient("YOUR_PRO_API_KEY")

	conn, err := client.Connect(ctx)
	if err != nil {
		panic(err)
	}
	defer conn.Close()

	if err := conn.Subscribe(ctx, geckows.ChannelCGSimplePrice); err != nil {
		panic(err)
	}

	if err := conn.SetCGSimplePrice(ctx, []string{"bitcoin", "ethereum"}, "usd"); err != nil {
		panic(err)
	}

	message, err := conn.Read(ctx)
	if err != nil {
		panic(err)
	}

	if update, ok := message.(geckows.CGSimplePriceUpdate); ok && update.Price != nil {
		fmt.Printf("%s/%s: %f\n", update.CoinID, update.VSCurrency, update.Price.Float64())
	}
}
```

## Tests

`make test` runs the unit tests. `make test-integration` calls every endpoint of the live API and needs a
CoinGecko Demo API key, read from the `COINGECKO_DEMO_API_KEY` environment variable or from a `.env` file:

- **Local**: `cp .env.example .env` and set the key. The file is ignored by git.
- **CI**: add the key as a repository secret named `COINGECKO_DEMO_API_KEY`. The integration tests do not run on
  pull requests from forks or Dependabot, which have no access to it.

Endpoints and options that need a paid plan only have their request checked, and are reported as skipped.
Response fields missing from our types are logged, `make test-integration ARGS=-strict-fields` fails on them.
A weekly CI run does the same, to find changes in the API.
