package types

// WalletBalancesResponse is the response of the token balances by wallet address endpoint.
type WalletBalancesResponse struct {
	Data WalletBalancesData `json:"data"`
}

// WalletBalancesData holds the token balances of a wallet.
type WalletBalancesData struct {
	ID         string         `json:"id"`
	Type       string         `json:"type"`
	Attributes WalletBalances `json:"attributes"`
}

// WalletBalances holds the token balances of a wallet across the requested networks.
type WalletBalances struct {
	WalletAddress string                 `json:"wallet_address"`
	TotalValueUsd string                 `json:"total_value_usd"`
	TotalHoldings int64                  `json:"total_holdings"`
	Networks      []WalletNetworkBalance `json:"networks"`
	Balances      []WalletTokenBalance   `json:"balances"`
}

// WalletNetworkBalance summarises the holdings of a wallet on a network.
type WalletNetworkBalance struct {
	Network       string `json:"network"`
	ValueUsd      string `json:"value_usd"`
	Holdings      int64  `json:"holdings"`
	LastUpdatedAt string `json:"last_updated_at"`
}

// WalletTokenBalance is the balance of a wallet for a token.
type WalletTokenBalance struct {
	Network                  string  `json:"network"`
	Address                  string  `json:"address"`
	TokenType                string  `json:"token_type"`
	Name                     string  `json:"name"`
	Symbol                   string  `json:"symbol"`
	Decimals                 int64   `json:"decimals"`
	CoingeckoCoinID          *string `json:"coingecko_coin_id"`
	BalanceRaw               string  `json:"balance_raw"`
	Balance                  *string `json:"balance"`
	PriceUsd                 *string `json:"price_usd"`
	ValueUsd                 *string `json:"value_usd"`
	H24PriceChangePercentage *string `json:"h24_price_change_percentage"`
	TotalReserveInUsd        *string `json:"total_reserve_in_usd"`
}

// WalletTransfersResponse is the response of the token transfers by wallet address endpoint.
type WalletTransfersResponse struct {
	Data []WalletTransfer `json:"data"`
	Meta CursorMeta       `json:"meta"`
}

// WalletTransfer is a token transfer in or out of a wallet.
type WalletTransfer struct {
	ID         string                   `json:"id"`
	Type       string                   `json:"type"`
	Attributes WalletTransferAttributes `json:"attributes"`
}

// WalletTransferAttributes holds the details of a token transfer.
type WalletTransferAttributes struct {
	BlockNumber    int64   `json:"block_number"`
	BlockTimestamp string  `json:"block_timestamp"`
	TxHash         string  `json:"tx_hash"`
	Direction      string  `json:"direction"`
	FromAddress    string  `json:"from_address"`
	ToAddress      string  `json:"to_address"`
	TokenAddress   string  `json:"token_address"`
	Name           string  `json:"name"`
	Symbol         string  `json:"symbol"`
	Decimals       int64   `json:"decimals"`
	AmountRaw      string  `json:"amount_raw"`
	Amount         *string `json:"amount"`
}

// WalletPnlResponse is the response of the PnL by wallet address endpoint.
type WalletPnlResponse struct {
	Data WalletPnlData `json:"data"`
}

// WalletPnlData holds the PnL of a wallet.
type WalletPnlData struct {
	ID         string    `json:"id"`
	Type       string    `json:"type"`
	Attributes WalletPnl `json:"attributes"`
}

// WalletPnl holds the PnL of a wallet across the requested networks.
type WalletPnl struct {
	WalletAddress         string             `json:"wallet_address"`
	TotalRealizedPnlUsd   string             `json:"total_realized_pnl_usd"`
	TotalUnrealizedPnlUsd string             `json:"total_unrealized_pnl_usd"`
	TotalTokens           int64              `json:"total_tokens"`
	Networks              []WalletNetworkPnl `json:"networks"`
	TokenStats            []WalletTokenPnl   `json:"token_stats"`
}

// WalletNetworkPnl summarises the PnL of a wallet on a network.
type WalletNetworkPnl struct {
	Network          string `json:"network"`
	RealizedPnlUsd   string `json:"realized_pnl_usd"`
	UnrealizedPnlUsd string `json:"unrealized_pnl_usd"`
	Tokens           int64  `json:"tokens"`
}

// WalletTokenPnl holds the trading stats and PnL of a wallet for a token.
type WalletTokenPnl struct {
	Network              string  `json:"network"`
	Address              string  `json:"address"`
	Name                 string  `json:"name"`
	Symbol               string  `json:"symbol"`
	Decimals             int64   `json:"decimals"`
	RealizedPnlUsd       string  `json:"realized_pnl_usd"`
	UnrealizedPnlUsd     *string `json:"unrealized_pnl_usd"`
	AverageBuyPriceUsd   string  `json:"average_buy_price_usd"`
	AverageSellPriceUsd  string  `json:"average_sell_price_usd"`
	TotalBuyCount        int64   `json:"total_buy_count"`
	TotalSellCount       int64   `json:"total_sell_count"`
	TotalBuyTokenAmount  string  `json:"total_buy_token_amount"`
	TotalSellTokenAmount string  `json:"total_sell_token_amount"`
	TotalBuyUsd          string  `json:"total_buy_usd"`
	TotalSellUsd         string  `json:"total_sell_usd"`
}
