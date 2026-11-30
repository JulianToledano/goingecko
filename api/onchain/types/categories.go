package types

// CategoriesResponse is the response of the categories list endpoint.
type CategoriesResponse struct {
	Data []Category `json:"data"`
}

// Category is a GeckoTerminal onchain category.
type Category struct {
	ID         string             `json:"id"`
	Type       string             `json:"type"`
	Attributes CategoryAttributes `json:"attributes"`
}

// CategoryAttributes holds the market data of a GeckoTerminal category. VolumeChangePercentage
// populates the h1, h6, h12 and h24 windows.
type CategoryAttributes struct {
	Name                   string         `json:"name"`
	Description            string         `json:"description"`
	VolumeChangePercentage IntervalValues `json:"volume_change_percentage"`
	ReserveInUsd           string         `json:"reserve_in_usd"`
	FdvUsd                 string         `json:"fdv_usd"`
	H24VolumeUsd           string         `json:"h24_volume_usd"`
	H24TxCount             int64          `json:"h24_tx_count"`
}
