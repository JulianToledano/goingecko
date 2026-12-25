package types

import (
	"encoding/json"

	"github.com/JulianToledano/goingecko/v3/api/internal"
	"github.com/JulianToledano/goingecko/v3/api/types"
)

type Market struct {
	ID                                         string          `json:"ID"`
	Symbol                                     string          `json:"symbol"`
	Name                                       string          `json:"name"`
	Image                                      string          `json:"image"`
	CurrentPrice                               float64         `json:"current_price"`
	MarketCap                                  float64         `json:"market_cap"`
	MarketCapRank                              int64           `json:"market_cap_rank"`
	FullyDilutedValuation                      float64         `json:"fully_diluted_valuation"`
	TotalVolume                                float64         `json:"total_volume"`
	HighDay                                    float64         `json:"high_24h"`
	LowDay                                     float64         `json:"low_24h"`
	PriceChangeDay                             float64         `json:"price_change_24h"`
	PriceChangePercentageDay                   float64         `json:"price_change_percentage_24h"`
	MarketCapChangeDay                         float64         `json:"market_cap_change_24h"`
	MarketCapChangePercentageDay               float64         `json:"market_cap_change_percentage_24h"`
	CirculatingSupply                          float64         `json:"circulating_supply"`
	TotalSupply                                float64         `json:"total_supply"`
	MaxSupply                                  float64         `json:"max_supply"`
	Ath                                        float64         `json:"ath"`
	AthChangePercentage                        float64         `json:"ath_change_percentage"`
	AthDate                                    string          `json:"ath_date"`
	Atl                                        float64         `json:"atl"`
	AtlChangePercentage                        float64         `json:"atl_change_percentage"`
	AtlDate                                    string          `json:"atl_date"`
	Roi                                        types.Roi       `json:"roi"`
	LastUpdated                                string          `json:"last_updated"`
	SparklineInWeek                            types.Sparkline `json:"sparkline_in_7d"`
	PriceChangePercentageTwoWeeksInCurrency    float64         `json:"price_change_percentage_14d_in_currency"`
	PriceChangePercentageHourInCurrency        float64         `json:"price_change_percentage_1h_in_currency"`
	PriceChangePercentageThreeMonthsInCurrency float64         `json:"price_change_percentage_200d_in_currency"`
	PriceChangePercentageDayInCurrency         float64         `json:"price_change_percentage_24h_in_currency"`
	PriceChangePercentageMonthInCurrency       float64         `json:"price_change_percentage_30d_in_currency"`
	PriceChangePercentageWeekInCurrency        float64         `json:"price_change_percentage_7d_in_currency"`
	PriceChangePercentageYearInCurrency        float64         `json:"price_change_percentage_1y_in_currency"`

	// present has the fields returned by the API, see Has
	present internal.Presence
}

// Has reports whether the API returned a value for a field, given its JSON name, such as
// "price_change_percentage_24h". Fields that are null or missing in the response are decoded as zero, use Has to
// tell them apart from an actual zero. It is always false if the value was not decoded from JSON.
func (v Market) Has(field string) bool { return internal.Has[Market](v.present, field) }

// UnmarshalJSON implements json.Unmarshaler.
func (v *Market) UnmarshalJSON(data []byte) error {
	type plain Market // without methods, to not call UnmarshalJSON again
	if err := json.Unmarshal(data, (*plain)(v)); err != nil {
		return err
	}
	present, err := internal.DecodePresence[Market](data)
	if err != nil {
		return err
	}
	v.present = present
	return nil
}
