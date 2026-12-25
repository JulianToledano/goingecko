package types

import "github.com/JulianToledano/goingecko/v3/api/types"

type Trending struct {
	Coins      []coin     `json:"coins"`
	Categories []Category `json:"categories"`
	Nfts       []Nft      `json:"nfts"`
	Rwas       []Rwa      `json:"rwas"`
}

type coin struct {
	Item item `json:"item"`
}

type item struct {
	ID            string   `json:"id"`
	Name          string   `json:"name"`
	Symbol        string   `json:"symbol"`
	MarketCapRank int64    `json:"market_cap_rank"`
	Thumb         string   `json:"thumb"`
	Large         string   `json:"large"`
	Score         float64  `json:"score"`
	CoinID        int64    `json:"coin_id"`
	Slug          string   `json:"slug"`
	Small         string   `json:"small"`
	PriceBtc      float64  `json:"price_btc"`
	Data          CoinData `json:"data"`
}

// CoinData is the market data of a trending coin. Market cap and volume are formatted in USD.
type CoinData struct {
	Price                    float64          `json:"price"`
	PriceBtc                 string           `json:"price_btc"`
	PriceChangePercentage24h types.PriceRates `json:"price_change_percentage_24h"`
	MarketCap                string           `json:"market_cap"`
	MarketCapBtc             string           `json:"market_cap_btc"`
	TotalVolume              string           `json:"total_volume"`
	TotalVolumeBtc           string           `json:"total_volume_btc"`
	Sparkline                string           `json:"sparkline"`
	Content                  *Content         `json:"content"`
}

type Content struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

type Category struct {
	ID                int64        `json:"id"`
	Name              string       `json:"name"`
	Slug              string       `json:"slug"`
	CoinsCount        string       `json:"coins_count"`
	MarketCap1hChange float64      `json:"market_cap_1h_change"`
	Top3CoinsImages   []string     `json:"top_3_coins_images"`
	Data              CategoryData `json:"data"`
}

type CategoryData struct {
	MarketCap                    float64            `json:"market_cap"`
	MarketCapBtc                 float64            `json:"market_cap_btc"`
	TotalVolume                  float64            `json:"total_volume"`
	TotalVolumeBtc               float64            `json:"total_volume_btc"`
	MarketCapChangePercentage24h map[string]float64 `json:"market_cap_change_percentage_24h"`
	Sparkline                    string             `json:"sparkline"`
}

type Nft struct {
	ID                            string  `json:"id"`
	Name                          string  `json:"name"`
	Symbol                        string  `json:"symbol"`
	Thumb                         string  `json:"thumb"`
	NftContractID                 int64   `json:"nft_contract_id"`
	NativeCurrencySymbol          string  `json:"native_currency_symbol"`
	FloorPriceInNativeCurrency    float64 `json:"floor_price_in_native_currency"`
	FloorPrice24hPercentageChange float64 `json:"floor_price_24h_percentage_change"`
	Data                          NftData `json:"data"`
}

// NftData is the market data of a trending NFT. Prices and volume include the currency symbol.
type NftData struct {
	FloorPrice                         string   `json:"floor_price"`
	FloorPriceInUsd24hPercentageChange string   `json:"floor_price_in_usd_24h_percentage_change"`
	H24Volume                          string   `json:"h24_volume"`
	H24AverageSalePrice                string   `json:"h24_average_sale_price"`
	Sparkline                          string   `json:"sparkline"`
	Content                            *Content `json:"content"`
}

// Rwa is a trending real world asset.
type Rwa struct {
	ID            string  `json:"id"`
	Name          string  `json:"name"`
	Symbol        string  `json:"symbol"`
	Thumb         string  `json:"thumb"`
	MarketCapRank int64   `json:"market_cap_rank"`
	Data          RwaData `json:"data"`
}

type RwaData struct {
	BenchmarkPrice           float64 `json:"benchmark_price"`
	SpotPrice                float64 `json:"spot_price"`
	PriceChangePercentage24h float64 `json:"price_change_percentage_24h"`
}
