package types

import "github.com/JulianToledano/goingecko/v3/api/types"

type CoinID struct {
	ID                        string                    `json:"id"`
	Symbol                    string                    `json:"symbol"`
	Name                      string                    `json:"name"`
	AssetPlatformID           string                    `json:"asset_platform_id"`
	BlockTimeInMinutes        int64                     `json:"block_time_in_minutes"`
	HashingAlgorithm          string                    `json:"hashing_algorithm"`
	Categories                []string                  `json:"categories"`
	Localization              types.Localization        `json:"localization"`
	Description               types.Description         `json:"description"`
	Links                     types.Links               `json:"links"`
	Image                     types.Image               `json:"image"`
	CountryOrigin             string                    `json:"country_origin"`
	GenesisData               string                    `json:"genesis_date"`
	SentimentVotesUpPercent   float64                   `json:"sentiment_votes_up_percentage"`
	SentimentVotesDownPercent float64                   `json:"sentiment_votes_down_percentage"`
	MarketCapRank             int64                     `json:"market_cap_rank"`
	CoingeckoRank             int64                     `json:"coingecko_rank"`
	CoingeckoScore            float64                   `json:"coingecko_score"`
	DeveloperScore            float64                   `json:"developer_score"`
	CommunityScore            float64                   `json:"community_score"`
	LiquidityScore            float64                   `json:"liquidity_score"`
	PublicInterestScore       float64                   `json:"public_interest_score"`
	MarketData                types.MarketData          `json:"market_data"`
	CommunityData             types.CommunityData       `json:"community_data"`
	DeveloperData             types.DeveloperData       `json:"developer_data"`
	PublicInterestStats       types.PublicInterestStats `json:"public_interest_stats"`
	Tickers                   []types.Ticker            `json:"tickers"`
	Platforms                 map[string]string         `json:"platforms"`
	// ContractAddress is only returned for tokens.
	ContractAddress    string                          `json:"contract_address"`
	WebSlug            string                          `json:"web_slug"`
	DetailPlatforms    map[string]types.DetailPlatform `json:"detail_platforms"`
	PublicNotice       *string                         `json:"public_notice"`
	AdditionalNotices  []string                        `json:"additional_notices"`
	PreviewListing     bool                            `json:"preview_listing"`
	HasSupplyBreakdown bool                            `json:"has_supply_breakdown"`
	ListingCurrency    *string                         `json:"listing_currency"`
	ListingSource      *string                         `json:"listing_source"`
	ListingSourceURL   *string                         `json:"listing_source_url"`
	// ListingPrice and ListingTimestamp have only been seen as null, so their type is unknown.
	ListingPrice                    any    `json:"listing_price"`
	ListingTimestamp                any    `json:"listing_timestamp"`
	WatchlistPortfolioUsers         int64  `json:"watchlist_portfolio_users"`
	MarketCapRankWithRehypothecated *int64 `json:"market_cap_rank_with_rehypothecated"`
	// IcoData is only returned for coins that had an ICO.
	IcoData       *types.IcoData       `json:"ico_data"`
	StatusUpdates []types.StatusUpdate `json:"status_updates"`
	LastUpdated   string               `json:"last_updated"`
}

type ReposUrl struct {
	Github    []string `json:"github"`
	Bitbucket []string `json:"bitbucket"`
}
