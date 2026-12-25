package types

import (
	"encoding/json"

	"github.com/JulianToledano/goingecko/v3/api/internal"
)

type Description struct {
	En   string `json:"en"`
	De   string `json:"de"`
	Es   string `json:"es"`
	Fr   string `json:"fr"`
	It   string `json:"it"`
	Pl   string `json:"pl"`
	Ro   string `json:"ro"`
	Hu   string `json:"hu"`
	Nl   string `json:"nl"`
	Pt   string `json:"pt"`
	Sv   string `json:"sv"`
	Vi   string `json:"vi"`
	Tr   string `json:"tr"`
	Ru   string `json:"ru"`
	Ja   string `json:"ja"`
	Zh   string `json:"zh"`
	Ko   string `json:"ko"`
	Ar   string `json:"ar"`
	Th   string `json:"th"`
	ID   string `json:"id"`
	Zhtw string `json:"zh-tw"`
	Cs   string `json:"cs"`
	Da   string `json:"da"`
	El   string `json:"el"`
	Hi   string `json:"hi"`
	No   string `json:"no"`
	Sk   string `json:"sk"`
	Uk   string `json:"uk"`
	He   string `json:"he"`
	Fi   string `json:"fi"`
	Bg   string `json:"bg"`
	Hr   string `json:"hr"`
	Lt   string `json:"lt"`
	Sl   string `json:"sl"`
}

type Links struct {
	Homepage                    []string `json:"homepage"`
	BlockchainSite              []string `json:"blockchain_site"`
	OfficialForumURL            []string `json:"official_forum_url"`
	ChatURL                     []string `json:"chat_url"`
	AnnouncementURL             []string `json:"announcement_url"`
	TwitterScreenName           string   `json:"twitter_screen_name"`
	FacebookUsername            string   `json:"facebook_username"`
	BitcointalkThreadIdentifier float64  `json:"bitcointalk_thread_identifier"`
	TelegramChannelIdentifier   string   `json:"telegram_channel_identifier"`
	SubredditURL                string   `json:"subreddit_url"`
	ReposURL                    ReposUrl `json:"repos_url"`
	Whitepaper                  string   `json:"whitepaper"`
	SnapshotURL                 *string  `json:"snapshot_url"`
}

type ReposUrl struct {
	Github    []string `json:"github"`
	Bitbucket []string `json:"bitbucket"`
}

type Roi struct {
	Time       float64 `json:"times"`
	Currency   string  `json:"currency"`
	Percentage float64 `json:"percentage"`
}

type Sparkline struct {
	Price []float64 `json:"price"`
}

type Ticker struct {
	Base                   string       `json:"base"`
	Target                 string       `json:"target"`
	Market                 MarketTicker `json:"market"`
	Last                   float64      `json:"last"`
	Volume                 float64      `json:"volume"`
	ConvertedLast          Converted    `json:"converted_last"`
	ConvertedVolume        Converted    `json:"converted_volume"`
	TrustScore             string       `json:"trust_score"`
	BidAskSpreadPercentage float64      `json:"bid_ask_spread_percentage"`
	Timestamp              string       `json:"timestamp"`
	LastTradedAt           string       `json:"last_traded_at"`
	LastFetchAt            string       `json:"last_fetch_at"`
	IsAnomaly              bool         `json:"is_anomaly"`
	IsStale                bool         `json:"is_stale"`
	TradeURL               string       `json:"trade_url"`
	TokenInfoURL           *string      `json:"token_info_url"`
	CoinID                 string       `json:"coin_id"`
	TargetCoinID           string       `json:"target_coin_id"`
	CoinMcapUsd            float64      `json:"coin_mcap_usd"`
	// CostToMoveUpUsd and CostToMoveDownUsd are returned when the 2% orderbook depth is requested.
	CostToMoveUpUsd   *float64 `json:"cost_to_move_up_usd"`
	CostToMoveDownUsd *float64 `json:"cost_to_move_down_usd"`
}

type MarketTicker struct {
	Name                string `json:"name"`
	Identifier          string `json:"identifier"`
	HasTradingIncentive bool   `json:"has_trading_incentive"`
	// Logo is returned when the exchange logo is requested.
	Logo string `json:"logo"`
}

type Converted struct {
	Btc float64 `json:"btc"`
	Eth float64 `json:"eth"`
	Usd float64 `json:"usd"`
}

type Image struct {
	Thumb string `json:"thumb"`
	Small string `json:"small"`
	Large string `json:"large"`
}

type Localization struct {
	En   string `json:"en"`
	De   string `json:"de"`
	Es   string `json:"es"`
	Fr   string `json:"fr"`
	It   string `json:"it"`
	Pl   string `json:"pl"`
	Ro   string `json:"ro"`
	Hu   string `json:"hu"`
	Nl   string `json:"nl"`
	Pt   string `json:"pt"`
	Sv   string `json:"sv"`
	Vi   string `json:"vi"`
	Tr   string `json:"tr"`
	Ru   string `json:"ru"`
	Ja   string `json:"ja"`
	Zh   string `json:"zh"`
	Zhtw string `json:"zh-tw"`
	Cs   string `json:"cs"`
	Da   string `json:"da"`
	El   string `json:"el"`
	Hi   string `json:"hi"`
	No   string `json:"no"`
	Sk   string `json:"sk"`
	Uk   string `json:"uk"`
	He   string `json:"he"`
	Fi   string `json:"fi"`
	Bg   string `json:"bg"`
	Hr   string `json:"hr"`
	Lt   string `json:"lt"`
	Sl   string `json:"sl"`
	// Deprecated: the API does not return this field, use Zhtw.
	Zhw string `json:"zhw"`
	Ko  string `json:"ko"`
	Ar  string `json:"ar"`
	Th  string `json:"th"`
	ID  string `json:"id"`
}

type CommunityData struct {
	FacebookLikes                float64 `json:"facebook_likes"`
	TwitterFollowers             float64 `json:"twitter_followers"`
	RedditAveragePosts           float64 `json:"reddit_average_posts_48h"`
	RedditAverageCommentsTwoDays float64 `json:"reddit_average_comments_48h"`
	RedditSubscribers            float64 `json:"reddit_subscribers"`
	RedditAccountsActiveTwoDays  float64 `json:"reddit_accounts_active_48h"`
	TelegramChannelUserCount     float64 `json:"telegram_channel_user_count"`
}

type DeveloperData struct {
	Forks                       float32   `json:"forks"`
	Stars                       float32   `json:"stars"`
	Subscribers                 float32   `json:"subscribers"`
	TotalIssues                 float32   `json:"total_issues"`
	ClosedIssues                float32   `json:"closed_issues"`
	PullRequestsMerged          float32   `json:"pull_requests_merged"`
	PullRequestContributors     float32   `json:"pull_request_contributors"`
	CodeAdditionsDeletionsMonth CodeStats `json:"code_additions_deletions_4_weeks"`
	CommitCountMonth            float32   `json:"commit_count_4_weeks"`
	MonthCommitActivitySeries   []float32 `json:"last_4_weeks_commit_activity_series"`
}

type CodeStats struct {
	Additions int64 `json:"additions"`
	Deletions int64 `json:"deletions"`
}

type PublicInterestStats struct {
	AlexaRank   float64  `json:"alexa_rank"`
	BingMatches *float64 `json:"bing_matches"`
}

type MarketData struct {
	CurrentPrice                          PriceRates `json:"current_price"`
	Roi                                   Roi        `json:"roi"`
	Ath                                   PriceRates `json:"ath"`
	AthChangePercentage                   PriceRates `json:"ath_change_percentage"`
	AthDate                               DateRates  `json:"ath_date"`
	Atl                                   PriceRates `json:"atl"`
	AtlChangePercentage                   PriceRates `json:"atl_change_percentage"`
	AtlDate                               DateRates  `json:"atl_date"`
	MarketCap                             PriceRates `json:"market_cap"`
	MarketCapRank                         int64      `json:"market_cap_rank"`
	FullyDilutedValuation                 PriceRates `json:"fully_diluted_valuation"`
	TotalVolume                           PriceRates `json:"total_volume"`
	High24                                PriceRates `json:"high_24h"`
	Low24                                 PriceRates `json:"low_24h"`
	PriceChangeDay                        float64    `json:"price_change_24h"`
	PriceChangePercentDay                 float64    `json:"price_change_percentage_24h"`
	PriceChangePercentWeek                float64    `json:"price_change_percentage_7d"`
	PriceChangePercentTwoWeeks            float64    `json:"price_change_percentage_14d"`
	PriceChangePercentMonth               float64    `json:"price_change_percentage_30d"`
	PriceChangePercentTwoMonths           float64    `json:"price_change_percentage_60d"`
	PriceChangePercentHalfYear            float64    `json:"price_change_percentage_200d"`
	PriceChangePercentYear                float64    `json:"price_change_percentage_1y"`
	MarketCapChangeDay                    float64    `json:"market_cap_change_24h"`
	MarketCapChangePercentDay             float64    `json:"market_cap_change_percentage_24h"`
	MarketCapChangeDayRates               PriceRates `json:"price_change_24h_in_currency"`
	PriceChangePercentageHourCurrency     PriceRates `json:"price_change_percentage_1h_in_currency"`
	PriceChangePercentageDayCurrency      PriceRates `json:"price_change_percentage_24h_in_currency"`
	PriceChangePercentageWeekCurrency     PriceRates `json:"price_change_percentage_7d_in_currency"`
	PriceChangePercentageTwoWeekCurrency  PriceRates `json:"price_change_percentage_14d_in_currency"`
	PriceChangePercentageMonthCurrency    PriceRates `json:"price_change_percentage_30d_in_currency"`
	PriceChangePercentageTwoMonthCurrency PriceRates `json:"price_change_percentage_60d_in_currency"`
	PriceChangePercentageHalfYearCurrency PriceRates `json:"price_change_percentage_200d_in_currency"`
	PriceChangePercentageYearCurrency     PriceRates `json:"price_change_percentage_1y_in_currency"`
	MarketCapChangeDayCurrency            PriceRates `json:"market_cap_change_24h_in_currency"`
	MarketCapChangePercentageDayCurrency  PriceRates `json:"market_cap_change_percentage_24h_in_currency"`
	TotalSupply                           float64    `json:"total_supply"`
	MaxSupply                             float64    `json:"max_supply"`
	CirculatingSupply                     float64    `json:"circulating_supply"`
	Sparkline                             Sparkline  `json:"sparkline_7d"`
	LastUpdated                           string     `json:"last_updated"`
	MarketCapRankWithRehypothecated       *int64     `json:"market_cap_rank_with_rehypothecated"`
	MarketCapFdvRatio                     *float64   `json:"market_cap_fdv_ratio"`
	// TotalValueLocked and its ratios are only returned for DeFi coins.
	TotalValueLocked         *TotalValueLocked `json:"total_value_locked"`
	McapToTvlRatio           *float64          `json:"mcap_to_tvl_ratio"`
	FdvToTvlRatio            *float64          `json:"fdv_to_tvl_ratio"`
	MaxSupplyInfinite        bool              `json:"max_supply_infinite"`
	OutstandingSupply        *float64          `json:"outstanding_supply"`
	OutstandingTokenValueUsd *float64          `json:"outstanding_token_value_usd"`

	// present has the fields returned by the API, see Has
	present internal.Presence
}

// Has reports whether the API returned a value for a field, given its JSON name, such as
// "max_supply". Fields that are null or missing in the response are decoded as zero, use Has to
// tell them apart from an actual zero. It is always false if the value was not decoded from JSON.
func (v MarketData) Has(field string) bool { return internal.Has[MarketData](v.present, field) }

// UnmarshalJSON implements json.Unmarshaler.
func (v *MarketData) UnmarshalJSON(data []byte) error {
	type plain MarketData // without methods, to not call UnmarshalJSON again
	if err := json.Unmarshal(data, (*plain)(v)); err != nil {
		return err
	}
	present, err := internal.DecodePresence[MarketData](data)
	if err != nil {
		return err
	}
	v.present = present
	return nil
}

type PriceRates struct {
	Aed  float64 `json:"aed"`
	Ars  float64 `json:"ars"`
	Aud  float64 `json:"aud"`
	Bch  float64 `json:"bch"`
	Bdt  float64 `json:"bdt"`
	Bhd  float64 `json:"bhd"`
	Bmd  float64 `json:"bmd"`
	Bnb  float64 `json:"bnb"`
	Brl  float64 `json:"brl"`
	Btc  float64 `json:"btc"`
	Cad  float64 `json:"cad"`
	Chf  float64 `json:"chf"`
	Clp  float64 `json:"clp"`
	Cny  float64 `json:"cny"`
	Czk  float64 `json:"czk"`
	Dkk  float64 `json:"dkk"`
	Dot  float64 `json:"dot"`
	Eos  float64 `json:"eos"`
	Eth  float64 `json:"eth"`
	Eur  float64 `json:"eur"`
	Gbp  float64 `json:"gbp"`
	Hkd  float64 `json:"hkd"`
	Huf  float64 `json:"huf"`
	Idr  float64 `json:"idr"`
	Ils  float64 `json:"ils"`
	Inr  float64 `json:"inr"`
	Jpy  float64 `json:"jpy"`
	Krw  float64 `json:"krw"`
	Kwd  float64 `json:"kwd"`
	Lkr  float64 `json:"lkr"`
	Ltc  float64 `json:"ltc"`
	Mmk  float64 `json:"mmk"`
	Mxn  float64 `json:"mxn"`
	Myr  float64 `json:"myr"`
	Ngn  float64 `json:"ngn"`
	Nok  float64 `json:"nok"`
	Nzd  float64 `json:"nzd"`
	Php  float64 `json:"php"`
	Pkr  float64 `json:"pkr"`
	Pln  float64 `json:"pln"`
	Rub  float64 `json:"rub"`
	Sar  float64 `json:"sar"`
	Sek  float64 `json:"sek"`
	Sgd  float64 `json:"sgd"`
	Thb  float64 `json:"thb"`
	Try  float64 `json:"try"`
	Twd  float64 `json:"twd"`
	Uah  float64 `json:"uah"`
	Usd  float64 `json:"usd"`
	Vef  float64 `json:"vef"`
	Vnd  float64 `json:"vnd"`
	Xag  float64 `json:"xag"`
	Xau  float64 `json:"xau"`
	Xdr  float64 `json:"xdr"`
	Xlm  float64 `json:"xlm"`
	Xrp  float64 `json:"xrp"`
	Yfi  float64 `json:"yfi"`
	Zar  float64 `json:"zar"`
	Bits float64 `json:"bits"`
	Link float64 `json:"link"`
	Sats float64 `json:"sats"`
	Gel  float64 `json:"gel"`
	Sol  float64 `json:"sol"`

	// present has the fields returned by the API, see Has
	present internal.Presence
}

// Has reports whether the API returned a value for a field, given its JSON name, such as
// "usd". Fields that are null or missing in the response are decoded as zero, use Has to
// tell them apart from an actual zero. It is always false if the value was not decoded from JSON.
func (v PriceRates) Has(field string) bool { return internal.Has[PriceRates](v.present, field) }

// UnmarshalJSON implements json.Unmarshaler.
func (v *PriceRates) UnmarshalJSON(data []byte) error {
	type plain PriceRates // without methods, to not call UnmarshalJSON again
	if err := json.Unmarshal(data, (*plain)(v)); err != nil {
		return err
	}
	present, err := internal.DecodePresence[PriceRates](data)
	if err != nil {
		return err
	}
	v.present = present
	return nil
}

type DateRates struct {
	Aed  string `json:"aed"`
	Ars  string `json:"ars"`
	Aud  string `json:"aud"`
	Bch  string `json:"bch"`
	Bdt  string `json:"bdt"`
	Bhd  string `json:"bhd"`
	Bmd  string `json:"bmd"`
	Bnb  string `json:"bnb"`
	Brl  string `json:"brl"`
	Btc  string `json:"btc"`
	Cad  string `json:"cad"`
	Chf  string `json:"chf"`
	Clp  string `json:"clp"`
	Cny  string `json:"cny"`
	Czk  string `json:"czk"`
	Dkk  string `json:"dkk"`
	Dot  string `json:"dot"`
	Eos  string `json:"eos"`
	Eth  string `json:"eth"`
	Eur  string `json:"eur"`
	Gbp  string `json:"gbp"`
	Hkd  string `json:"hkd"`
	Huf  string `json:"huf"`
	Idr  string `json:"idr"`
	Ils  string `json:"ils"`
	Inr  string `json:"inr"`
	Jpy  string `json:"jpy"`
	Krw  string `json:"krw"`
	Kwd  string `json:"kwd"`
	Lkr  string `json:"lkr"`
	Ltc  string `json:"ltc"`
	Mmk  string `json:"mmk"`
	Mxn  string `json:"mxn"`
	Myr  string `json:"myr"`
	Ngn  string `json:"ngn"`
	Nok  string `json:"nok"`
	Nzd  string `json:"nzd"`
	Php  string `json:"php"`
	Pkr  string `json:"pkr"`
	Pln  string `json:"pln"`
	Rub  string `json:"rub"`
	Sar  string `json:"sar"`
	Sek  string `json:"sek"`
	Sgd  string `json:"sgd"`
	Thb  string `json:"thb"`
	Try  string `json:"try"`
	Twd  string `json:"twd"`
	Uah  string `json:"uah"`
	Usd  string `json:"usd"`
	Vef  string `json:"vef"`
	Vnd  string `json:"vnd"`
	Xag  string `json:"xag"`
	Xau  string `json:"xau"`
	Xdr  string `json:"xdr"`
	Xlm  string `json:"xlm"`
	Xrp  string `json:"xrp"`
	Yfi  string `json:"yfi"`
	Zar  string `json:"zar"`
	Bits string `json:"bits"`
	Link string `json:"link"`
	Sats string `json:"sats"`
	Gel  string `json:"gel"`
	Sol  string `json:"sol"`
}

type CapRates struct {
	Aed  int64 `json:"aed"`
	Ars  int64 `json:"ars"`
	Aud  int64 `json:"aud"`
	Bch  int64 `json:"bch"`
	Bdt  int64 `json:"bdt"`
	Bhd  int64 `json:"bhd"`
	Bmd  int64 `json:"bmd"`
	Bnb  int64 `json:"bnb"`
	Brl  int64 `json:"brl"`
	Btc  int64 `json:"btc"`
	Cad  int64 `json:"cad"`
	Chf  int64 `json:"chf"`
	Clp  int64 `json:"clp"`
	Cny  int64 `json:"cny"`
	Czk  int64 `json:"czk"`
	Dkk  int64 `json:"dkk"`
	Dot  int64 `json:"dot"`
	Eos  int64 `json:"eos"`
	Eth  int64 `json:"eth"`
	Eur  int64 `json:"eur"`
	Gbp  int64 `json:"gbp"`
	Hkd  int64 `json:"hkd"`
	Huf  int64 `json:"huf"`
	Idr  int64 `json:"idr"`
	Ils  int64 `json:"ils"`
	Inr  int64 `json:"inr"`
	Jpy  int64 `json:"jpy"`
	Krw  int64 `json:"krw"`
	Kwd  int64 `json:"kwd"`
	Lkr  int64 `json:"lkr"`
	Ltc  int64 `json:"ltc"`
	Mmk  int64 `json:"mmk"`
	Mxn  int64 `json:"mxn"`
	Myr  int64 `json:"myr"`
	Ngn  int64 `json:"ngn"`
	Nok  int64 `json:"nok"`
	Nzd  int64 `json:"nzd"`
	Php  int64 `json:"php"`
	Pkr  int64 `json:"pkr"`
	Pln  int64 `json:"pln"`
	Rub  int64 `json:"rub"`
	Sar  int64 `json:"sar"`
	Sek  int64 `json:"sek"`
	Sgd  int64 `json:"sgd"`
	Thb  int64 `json:"thb"`
	Try  int64 `json:"try"`
	Twd  int64 `json:"twd"`
	Uah  int64 `json:"uah"`
	Usd  int64 `json:"usd"`
	Vef  int64 `json:"vef"`
	Vnd  int64 `json:"vnd"`
	Xag  int64 `json:"xag"`
	Xau  int64 `json:"xau"`
	Xdr  int64 `json:"xdr"`
	Xlm  int64 `json:"xlm"`
	Xrp  int64 `json:"xrp"`
	Yfi  int64 `json:"yfi"`
	Zar  int64 `json:"zar"`
	Bits int64 `json:"bits"`
	Link int64 `json:"link"`
	Sats int64 `json:"sats"`
}

type TotalValueLocked struct {
	Btc float64 `json:"btc"`
	Usd float64 `json:"usd"`
}

// DetailPlatform describes the contract of a coin on an asset platform.
type DetailPlatform struct {
	DecimalPlace     *int64 `json:"decimal_place"`
	ContractAddress  string `json:"contract_address"`
	GeckoterminalURL string `json:"geckoterminal_url"`
}

// StatusUpdate is an announcement published by a coin or an exchange.
type StatusUpdate struct {
	Description string              `json:"description"`
	Category    string              `json:"category"`
	CreatedAt   string              `json:"created_at"`
	User        string              `json:"user"`
	UserTitle   string              `json:"user_title"`
	Pin         bool                `json:"pin"`
	Project     StatusUpdateProject `json:"project"`
}

type StatusUpdateProject struct {
	Type   string `json:"type"`
	ID     string `json:"id"`
	Name   string `json:"name"`
	Symbol string `json:"symbol"`
	Image  Image  `json:"image"`
}

// IcoData describes the ICO of a coin. The API returns its amounts either as numbers or as strings.
type IcoData struct {
	IcoStartDate            string       `json:"ico_start_date"`
	IcoEndDate              string       `json:"ico_end_date"`
	ShortDesc               string       `json:"short_desc"`
	Description             string       `json:"description"`
	Links                   IcoLinks     `json:"links"`
	SoftcapCurrency         string       `json:"softcap_currency"`
	HardcapCurrency         string       `json:"hardcap_currency"`
	TotalRaisedCurrency     string       `json:"total_raised_currency"`
	SoftcapAmount           *json.Number `json:"softcap_amount"`
	HardcapAmount           *json.Number `json:"hardcap_amount"`
	TotalRaised             *json.Number `json:"total_raised"`
	QuotePreSaleCurrency    string       `json:"quote_pre_sale_currency"`
	BasePreSaleAmount       *json.Number `json:"base_pre_sale_amount"`
	QuotePreSaleAmount      *json.Number `json:"quote_pre_sale_amount"`
	QuotePublicSaleCurrency string       `json:"quote_public_sale_currency"`
	BasePublicSaleAmount    float64      `json:"base_public_sale_amount"`
	QuotePublicSaleAmount   float64      `json:"quote_public_sale_amount"`
	AcceptingCurrencies     string       `json:"accepting_currencies"`
	CountryOrigin           string       `json:"country_origin"`
	PreSaleStartDate        *string      `json:"pre_sale_start_date"`
	PreSaleEndDate          *string      `json:"pre_sale_end_date"`
	WhitelistURL            string       `json:"whitelist_url"`
	WhitelistStartDate      *string      `json:"whitelist_start_date"`
	WhitelistEndDate        *string      `json:"whitelist_end_date"`
	BountyDetailURL         string       `json:"bounty_detail_url"`
	AmountForSale           *json.Number `json:"amount_for_sale"`
	KycRequired             bool         `json:"kyc_required"`
	WhitelistAvailable      *bool        `json:"whitelist_available"`
	PreSaleAvailable        *bool        `json:"pre_sale_available"`
	PreSaleEnded            bool         `json:"pre_sale_ended"`
}

type IcoLinks struct {
	Web        string `json:"web"`
	Blog       string `json:"blog"`
	Github     string `json:"github"`
	Twitter    string `json:"twitter"`
	Facebook   string `json:"facebook"`
	Telegram   string `json:"telegram"`
	Whitepaper string `json:"whitepaper"`
	Slack      string `json:"slack"`
	Linkedin   string `json:"linkedin"`
}
