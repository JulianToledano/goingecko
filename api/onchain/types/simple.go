package types

// TokenPriceResponse is the response of the onchain token price endpoints.
type TokenPriceResponse struct {
	Data TokenPriceData `json:"data"`
}

// TokenPriceData holds the requested token prices.
type TokenPriceData struct {
	ID         string               `json:"id"`
	Type       string               `json:"type"`
	Attributes TokenPriceAttributes `json:"attributes"`
}

// TokenPriceAttributes maps each requested token to its values. Keys are token addresses for the
// single network endpoint and `network_id:token_address` pairs for the across networks endpoint.
// Optional maps are only populated when the matching include option is set, and values the API
// reports as null (e.g. unverified market caps) are decoded as empty strings.
type TokenPriceAttributes struct {
	TokenPrices              map[string]string `json:"token_prices"`
	MarketCapUsd             map[string]string `json:"market_cap_usd"`
	H24VolumeUsd             map[string]string `json:"h24_volume_usd"`
	H24PriceChangePercentage map[string]string `json:"h24_price_change_percentage"`
	TotalReserveInUsd        map[string]string `json:"total_reserve_in_usd"`
	LastTradeTimestamp       map[string]string `json:"last_trade_timestamp"`
}
