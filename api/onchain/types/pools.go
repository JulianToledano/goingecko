package types

// PoolResponse is the response of the specific pool data endpoint.
type PoolResponse struct {
	Data     Pool               `json:"data"`
	Included []IncludedResource `json:"included"`
}

// PoolsResponse is the response of the endpoints returning a list of pools.
type PoolsResponse struct {
	Data     []Pool             `json:"data"`
	Included []IncludedResource `json:"included"`
}

// Pool is a DEX liquidity pool.
type Pool struct {
	ID            string            `json:"id"`
	Type          string            `json:"type"`
	Attributes    PoolAttributes    `json:"attributes"`
	Relationships PoolRelationships `json:"relationships"`
}

// PoolAttributes is the union of the pool attributes returned by the onchain endpoints.
// Fields that an endpoint does not return keep their zero value.
type PoolAttributes struct {
	Address       string `json:"address"`
	Name          string `json:"name"`
	PoolCreatedAt string `json:"pool_created_at"`
	// PoolName and PoolFeePercentage are returned by the specific and multiple pools endpoints.
	PoolName          string  `json:"pool_name"`
	PoolFeePercentage *string `json:"pool_fee_percentage"`

	BaseTokenPriceUsd             string  `json:"base_token_price_usd"`
	BaseTokenPriceNativeCurrency  *string `json:"base_token_price_native_currency"`
	BaseTokenPriceQuoteToken      *string `json:"base_token_price_quote_token"`
	QuoteTokenPriceUsd            string  `json:"quote_token_price_usd"`
	QuoteTokenPriceNativeCurrency *string `json:"quote_token_price_native_currency"`
	QuoteTokenPriceBaseToken      *string `json:"quote_token_price_base_token"`
	// TokenPriceUsd is the price of the queried token, returned by the token related pool endpoints.
	TokenPriceUsd string `json:"token_price_usd"`

	// The balance and liquidity fields are returned when the pool composition is requested.
	BaseTokenBalance       string `json:"base_token_balance"`
	BaseTokenLiquidityUsd  string `json:"base_token_liquidity_usd"`
	QuoteTokenBalance      string `json:"quote_token_balance"`
	QuoteTokenLiquidityUsd string `json:"quote_token_liquidity_usd"`

	FdvUsd                    *string `json:"fdv_usd"`
	MarketCapUsd              *string `json:"market_cap_usd"`
	ReserveInUsd              *string `json:"reserve_in_usd"`
	LockedLiquidityPercentage *string `json:"locked_liquidity_percentage"`

	PriceChangePercentage IntervalValues `json:"price_change_percentage"`
	Transactions          Transactions   `json:"transactions"`
	VolumeUsd             IntervalValues `json:"volume_usd"`
	// NetBuyVolumeUsd, BuyVolumeUsd and SellVolumeUsd are returned when the volume breakdown is requested.
	NetBuyVolumeUsd *IntervalValues `json:"net_buy_volume_usd"`
	BuyVolumeUsd    *IntervalValues `json:"buy_volume_usd"`
	SellVolumeUsd   *IntervalValues `json:"sell_volume_usd"`
	// H24VolumeUsd and H24TxCount are returned by the pools by category endpoint.
	H24VolumeUsd string `json:"h24_volume_usd"`
	H24TxCount   int64  `json:"h24_tx_count"`

	// The community fields are returned when GeckoTerminal community data is requested.
	SentimentVotePositivePercentage *float64 `json:"sentiment_vote_positive_percentage"`
	SentimentVoteNegativePercentage *float64 `json:"sentiment_vote_negative_percentage"`
	CommunitySusReport              *int64   `json:"community_sus_report"`

	// TrendingRank is returned by the trending search pools endpoint.
	TrendingRank int64 `json:"trending_rank"`
	// LastTradeTimestamp is returned for pools included in token responses.
	LastTradeTimestamp string            `json:"last_trade_timestamp"`
	LaunchpadDetails   *LaunchpadDetails `json:"launchpad_details"`
}

// PoolRelationships links a pool with its tokens, DEX and network.
type PoolRelationships struct {
	BaseToken  Relationship `json:"base_token"`
	QuoteToken Relationship `json:"quote_token"`
	Dex        Relationship `json:"dex"`
	Network    Relationship `json:"network"`
	// QuoteTokens is returned for pools with more than one quote token.
	QuoteTokens *RelationshipList `json:"quote_tokens"`
}

// IncludedResource is a related token, DEX or network returned under the top level `included` key.
type IncludedResource struct {
	ID         string             `json:"id"`
	Type       string             `json:"type"`
	Attributes IncludedAttributes `json:"attributes"`
}

// IncludedAttributes is the union of the token, DEX and network attributes of an included resource.
// DEX and network resources only populate the fields that apply to them.
type IncludedAttributes struct {
	Address                  string  `json:"address"`
	Name                     string  `json:"name"`
	Symbol                   string  `json:"symbol"`
	Decimals                 int64   `json:"decimals"`
	ImageURL                 *string `json:"image_url"`
	CoingeckoCoinID          *string `json:"coingecko_coin_id"`
	CoingeckoAssetPlatformID string  `json:"coingecko_asset_platform_id"`
}

// PoolInfoResponse is the response of the pool tokens info endpoint.
type PoolInfoResponse struct {
	Data     []TokenInfo        `json:"data"`
	Included []PoolInfoIncluded `json:"included"`
}

// PoolInfoIncluded is the pool returned under the `included` key of the pool tokens info endpoint.
type PoolInfoIncluded struct {
	ID         string                     `json:"id"`
	Type       string                     `json:"type"`
	Attributes PoolInfoIncludedAttributes `json:"attributes"`
}

// PoolInfoIncludedAttributes holds the token addresses and community data of a pool.
type PoolInfoIncludedAttributes struct {
	BaseTokenAddress                string   `json:"base_token_address"`
	QuoteTokenAddress               string   `json:"quote_token_address"`
	QuoteTokenAddresses             []string `json:"quote_token_addresses"`
	SentimentVotePositivePercentage float64  `json:"sentiment_vote_positive_percentage"`
	SentimentVoteNegativePercentage float64  `json:"sentiment_vote_negative_percentage"`
	CommunitySusReport              int64    `json:"community_sus_report"`
}
