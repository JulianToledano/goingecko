package types

import "github.com/JulianToledano/goingecko/v3/api/types"

type ContractAddressInfo struct {
	ID                              string                          `json:"id"`
	Symbol                          string                          `json:"symbol"`
	Name                            string                          `json:"name"`
	AssetPlatformId                 string                          `json:"asset_platform_id"`
	Platforms                       map[string]string               `json:"platforms"`
	BlockTimeInMinutes              int64                           `json:"block_time_in_minutes"`
	Hashing_algorithm               string                          `json:"hashing_algorithm"`
	Categories                      []string                        `json:"categories"`
	Localization                    types.Localization              `json:"localization"`
	Jescription                     types.Description               `json:"description"`
	Links                           types.Links                     `json:"links"`
	Image                           types.Image                     `json:"image"`
	CountryOrigin                   string                          `json:"country_origin"`
	GenesisDate                     string                          `json:"genesis_date"`
	Contract_address                string                          `json:"contract_address"`
	Sentiment_votes_up_percentage   float64                         `json:"sentiment_votes_up_percentage"`
	Sentiment_votes_down_percentage float64                         `json:"sentiment_votes_down_percentage"`
	IcoData                         IcoData                         `json:"ico_data"`
	MarketCapRank                   int64                           `json:"market_cap_rank"`
	CoingeckoRank                   int64                           `json:"coingecko_rank"`
	CoingeckoScore                  float64                         `json:"coingecko_score"`
	DeveloperScore                  float64                         `json:"developer_score"`
	CommunityScore                  float64                         `json:"community_score"`
	LiquidityScore                  float64                         `json:"liquidity_score"`
	PublicInterestScore             float64                         `json:"public_interest_score"`
	MarketData                      types.MarketData                `json:"market_data"`
	CommunityData                   types.CommunityData             `json:"community_data"`
	DeveloperData                   types.DeveloperData             `json:"developer_data"`
	PublicInterestStats             types.PublicInterestStats       `json:"public_interest_stats"`
	StatusUpdates                   []types.StatusUpdate            `json:"status_updates"`
	LastUpdated                     string                          `json:"last_updated"`
	Tickers                         []types.Ticker                  `json:"tickers"`
	WebSlug                         string                          `json:"web_slug"`
	DetailPlatforms                 map[string]types.DetailPlatform `json:"detail_platforms"`
	PublicNotice                    *string                         `json:"public_notice"`
	AdditionalNotices               []string                        `json:"additional_notices"`
	PreviewListing                  bool                            `json:"preview_listing"`
	HasSupplyBreakdown              bool                            `json:"has_supply_breakdown"`
	ListingCurrency                 *string                         `json:"listing_currency"`
	ListingSource                   *string                         `json:"listing_source"`
	ListingSourceURL                *string                         `json:"listing_source_url"`
	// ListingPrice and ListingTimestamp have only been seen as null, so their type is unknown.
	ListingPrice                    any    `json:"listing_price"`
	ListingTimestamp                any    `json:"listing_timestamp"`
	WatchlistPortfolioUsers         int64  `json:"watchlist_portfolio_users"`
	MarketCapRankWithRehypothecated *int64 `json:"market_cap_rank_with_rehypothecated"`
}

type IcoData = types.IcoData

type Links = types.IcoLinks
