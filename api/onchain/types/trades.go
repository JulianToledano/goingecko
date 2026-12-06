package types

// TradesResponse is the response of the pool, token and wallet trades endpoints.
type TradesResponse struct {
	Data []Trade    `json:"data"`
	Meta CursorMeta `json:"meta"`
}

// Trade is a DEX trade.
type Trade struct {
	ID         string          `json:"id"`
	Type       string          `json:"type"`
	Attributes TradeAttributes `json:"attributes"`
}

// TradeAttributes holds the details of a DEX trade.
type TradeAttributes struct {
	BlockNumber              int64  `json:"block_number"`
	BlockTimestamp           string `json:"block_timestamp"`
	TxHash                   string `json:"tx_hash"`
	TxFromAddress            string `json:"tx_from_address"`
	Kind                     string `json:"kind"`
	FromTokenAddress         string `json:"from_token_address"`
	ToTokenAddress           string `json:"to_token_address"`
	FromTokenAmount          string `json:"from_token_amount"`
	ToTokenAmount            string `json:"to_token_amount"`
	PriceFromInCurrencyToken string `json:"price_from_in_currency_token"`
	PriceToInCurrencyToken   string `json:"price_to_in_currency_token"`
	PriceFromInUsd           string `json:"price_from_in_usd"`
	PriceToInUsd             string `json:"price_to_in_usd"`
	VolumeInUsd              string `json:"volume_in_usd"`
	IsAnomalous              bool   `json:"is_anomalous"`
	// PoolAddress and PoolDex are returned by the token and wallet trades endpoints.
	PoolAddress string `json:"pool_address"`
	PoolDex     string `json:"pool_dex"`
}

// LiquidityEventsResponse is the response of the liquidity events by pool address endpoint.
type LiquidityEventsResponse struct {
	Data []LiquidityEvent `json:"data"`
	Meta CursorMeta       `json:"meta"`
}

// LiquidityEvent is an add or remove liquidity event of a pool.
type LiquidityEvent struct {
	ID         string                   `json:"id"`
	Type       string                   `json:"type"`
	Attributes LiquidityEventAttributes `json:"attributes"`
}

// LiquidityEventAttributes holds the details of a liquidity event.
type LiquidityEventAttributes struct {
	BlockNumber          int64  `json:"block_number"`
	BlockTimestamp       string `json:"block_timestamp"`
	TxHash               string `json:"tx_hash"`
	TxFromAddress        string `json:"tx_from_address"`
	Kind                 string `json:"kind"`
	BaseTokenAddress     string `json:"base_token_address"`
	BaseTokenAmount      string `json:"base_token_amount"`
	BaseTokenPriceInUsd  string `json:"base_token_price_in_usd"`
	QuoteTokenAddress    string `json:"quote_token_address"`
	QuoteTokenAmount     string `json:"quote_token_amount"`
	QuoteTokenPriceInUsd string `json:"quote_token_price_in_usd"`
	VolumeInUsd          string `json:"volume_in_usd"`
}

// TopTradersResponse is the response of the top token traders endpoint.
type TopTradersResponse struct {
	Data TopTradersData `json:"data"`
}

// TopTradersData holds the top traders of a token.
type TopTradersData struct {
	ID         string               `json:"id"`
	Type       string               `json:"type"`
	Attributes TopTradersAttributes `json:"attributes"`
}

// TopTradersAttributes holds the top traders of a token.
type TopTradersAttributes struct {
	Traders []Trader `json:"traders"`
}

// Trader holds the trading stats of a wallet for a token. Name, Label and Type are
// returned when address labels are requested.
type Trader struct {
	Address              string  `json:"address"`
	Name                 *string `json:"name"`
	Label                *string `json:"label"`
	Type                 *string `json:"type"`
	RealizedPnlUsd       string  `json:"realized_pnl_usd"`
	UnrealizedPnlUsd     *string `json:"unrealized_pnl_usd"`
	TokenBalance         *string `json:"token_balance"`
	AverageBuyPriceUsd   string  `json:"average_buy_price_usd"`
	AverageSellPriceUsd  string  `json:"average_sell_price_usd"`
	TotalBuyCount        int64   `json:"total_buy_count"`
	TotalSellCount       int64   `json:"total_sell_count"`
	TotalBuyTokenAmount  string  `json:"total_buy_token_amount"`
	TotalSellTokenAmount string  `json:"total_sell_token_amount"`
	TotalBuyUsd          string  `json:"total_buy_usd"`
	TotalSellUsd         string  `json:"total_sell_usd"`
	ExplorerURL          string  `json:"explorer_url"`
}
