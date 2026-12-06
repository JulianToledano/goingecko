package types

// TokenResponse is the response of the token data by token address endpoint.
type TokenResponse struct {
	Data     Token  `json:"data"`
	Included []Pool `json:"included"`
}

// TokensResponse is the response of the endpoints returning data for several tokens.
type TokensResponse struct {
	Data     []Token `json:"data"`
	Included []Pool  `json:"included"`
}

// Token is the market data of an onchain token.
type Token struct {
	ID            string             `json:"id"`
	Type          string             `json:"type"`
	Attributes    TokenAttributes    `json:"attributes"`
	Relationships TokenRelationships `json:"relationships"`
}

// TokenAttributes holds the market data of an onchain token.
type TokenAttributes struct {
	// Network is returned by the tokens data across networks endpoint.
	Network               string            `json:"network"`
	Address               string            `json:"address"`
	Name                  string            `json:"name"`
	Symbol                string            `json:"symbol"`
	Decimals              int64             `json:"decimals"`
	ImageURL              *string           `json:"image_url"`
	CoingeckoCoinID       *string           `json:"coingecko_coin_id"`
	TotalSupply           string            `json:"total_supply"`
	NormalizedTotalSupply string            `json:"normalized_total_supply"`
	PriceUsd              *string           `json:"price_usd"`
	FdvUsd                *string           `json:"fdv_usd"`
	TotalReserveInUsd     string            `json:"total_reserve_in_usd"`
	VolumeUsd             IntervalValues    `json:"volume_usd"`
	MarketCapUsd          *string           `json:"market_cap_usd"`
	LastTradeTimestamp    string            `json:"last_trade_timestamp"`
	LaunchpadDetails      *LaunchpadDetails `json:"launchpad_details"`
}

// TokenRelationships links a token with its top pools.
type TokenRelationships struct {
	TopPools RelationshipList `json:"top_pools"`
}

// TokenInfoResponse is the response of the token info by token address endpoint.
type TokenInfoResponse struct {
	Data TokenInfo `json:"data"`
}

// RecentlyUpdatedTokensResponse is the response of the most recently updated tokens endpoint.
type RecentlyUpdatedTokensResponse struct {
	Data     []TokenInfo        `json:"data"`
	Included []IncludedResource `json:"included"`
}

// TokenInfo is the metadata of an onchain token.
type TokenInfo struct {
	ID            string                 `json:"id"`
	Type          string                 `json:"type"`
	Attributes    TokenInfoAttributes    `json:"attributes"`
	Relationships TokenInfoRelationships `json:"relationships"`
}

// TokenInfoAttributes is the union of the token metadata returned by the token info endpoints.
// Fields that an endpoint does not return keep their zero value.
type TokenInfoAttributes struct {
	Address                    string            `json:"address"`
	Name                       string            `json:"name"`
	Symbol                     string            `json:"symbol"`
	Decimals                   int64             `json:"decimals"`
	ImageURL                   *string           `json:"image_url"`
	Image                      *TokenImage       `json:"image"`
	BannerImageURL             *string           `json:"banner_image_url"`
	CoingeckoCoinID            *string           `json:"coingecko_coin_id"`
	Websites                   []string          `json:"websites"`
	DiscordURL                 *string           `json:"discord_url"`
	FarcasterURL               *string           `json:"farcaster_url"`
	ZoraURL                    *string           `json:"zora_url"`
	TelegramHandle             *string           `json:"telegram_handle"`
	TwitterHandle              *string           `json:"twitter_handle"`
	Description                *string           `json:"description"`
	GtScore                    *float64          `json:"gt_score"`
	GtScoreDetails             *GtScoreDetails   `json:"gt_score_details"`
	GtVerified                 bool              `json:"gt_verified"`
	Categories                 []string          `json:"categories"`
	GtCategoryIDs              []string          `json:"gt_category_ids"`
	Holders                    *TokenHolders     `json:"holders"`
	MintAuthority              *string           `json:"mint_authority"`
	FreezeAuthority            *string           `json:"freeze_authority"`
	IsHoneypot                 HoneypotStatus    `json:"is_honeypot"`
	IsNsfw                     bool              `json:"is_nsfw"`
	DeveloperAddress           *string           `json:"developer_address"`
	DeveloperHoldingPercentage *string           `json:"developer_holding_percentage"`
	LaunchpadDetails           *LaunchpadDetails `json:"launchpad_details"`
	// MetadataUpdatedAt is returned by the most recently updated tokens endpoint.
	MetadataUpdatedAt string `json:"metadata_updated_at"`
}

// TokenImage holds the token image URLs in different sizes.
type TokenImage struct {
	Thumb string `json:"thumb"`
	Small string `json:"small"`
	Large string `json:"large"`
}

// GtScoreDetails is the breakdown of the GeckoTerminal score of a token.
type GtScoreDetails struct {
	Pool        float64 `json:"pool"`
	Transaction float64 `json:"transaction"`
	Creation    float64 `json:"creation"`
	Info        float64 `json:"info"`
	Holders     float64 `json:"holders"`
}

// TokenHolders summarizes the holders of a token. DistributionPercentage is keyed by
// holder buckets such as `top_10` or `11_20`.
type TokenHolders struct {
	Count                  int64             `json:"count"`
	DistributionPercentage map[string]string `json:"distribution_percentage"`
	LastUpdated            string            `json:"last_updated"`
}

// TokenInfoRelationships links token metadata with its pool or network, depending on the endpoint.
type TokenInfoRelationships struct {
	Pool    Relationship `json:"pool"`
	Network Relationship `json:"network"`
}
