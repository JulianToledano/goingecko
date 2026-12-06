package types

import (
	"encoding/json"
	"fmt"
)

// TopHoldersResponse is the response of the top token holders endpoint.
type TopHoldersResponse struct {
	Data TopHoldersData `json:"data"`
}

// TopHoldersData holds the top holders of a token.
type TopHoldersData struct {
	ID         string               `json:"id"`
	Type       string               `json:"type"`
	Attributes TopHoldersAttributes `json:"attributes"`
}

// TopHoldersAttributes holds the top holders of a token.
type TopHoldersAttributes struct {
	LastUpdatedAt string        `json:"last_updated_at"`
	Holders       []TokenHolder `json:"holders"`
}

// TokenHolder is a holder of a token. The PnL fields are returned when PnL details are requested.
type TokenHolder struct {
	Rank                    int64   `json:"rank"`
	Address                 string  `json:"address"`
	Label                   *string `json:"label"`
	Amount                  string  `json:"amount"`
	Percentage              string  `json:"percentage"`
	Value                   string  `json:"value"`
	AverageBuyPriceUsd      *string `json:"average_buy_price_usd"`
	TotalBuyCount           *int64  `json:"total_buy_count"`
	TotalSellCount          *int64  `json:"total_sell_count"`
	UnrealizedPnlUsd        *string `json:"unrealized_pnl_usd"`
	UnrealizedPnlPercentage *string `json:"unrealized_pnl_percentage"`
	RealizedPnlUsd          *string `json:"realized_pnl_usd"`
	RealizedPnlPercentage   *string `json:"realized_pnl_percentage"`
	ExplorerURL             string  `json:"explorer_url"`
}

// HoldersChartResponse is the response of the historical token holders chart endpoint.
type HoldersChartResponse struct {
	Data HoldersChartData `json:"data"`
	Meta HoldersChartMeta `json:"meta"`
}

// HoldersChartData holds the historical holder counts of a token.
type HoldersChartData struct {
	ID         string                 `json:"id"`
	Type       string                 `json:"type"`
	Attributes HoldersChartAttributes `json:"attributes"`
}

// HoldersChartAttributes holds the historical holder counts of a token.
type HoldersChartAttributes struct {
	TokenHoldersList []HoldersCountPoint `json:"token_holders_list"`
}

// HoldersChartMeta describes the token of the chart.
type HoldersChartMeta struct {
	Token *TokenMeta `json:"token"`
}

// HoldersCountPoint is a single [timestamp, holder_count] entry of a holders chart.
type HoldersCountPoint struct {
	Timestamp string
	Count     int64
}

// UnmarshalJSON decodes a [timestamp, holder_count] pair.
func (p *HoldersCountPoint) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil
	}

	var raw []json.RawMessage
	if err := json.Unmarshal(b, &raw); err != nil {
		return err
	}
	if len(raw) != 2 {
		return fmt.Errorf("holders chart point has %d elements, want 2", len(raw))
	}

	if err := json.Unmarshal(raw[0], &p.Timestamp); err != nil {
		return err
	}

	var count json.Number
	if err := json.Unmarshal(raw[1], &count); err != nil {
		return err
	}
	if n, err := count.Int64(); err == nil {
		p.Count = n
		return nil
	}
	f, err := count.Float64()
	if err != nil {
		return err
	}
	p.Count = int64(f)
	return nil
}

// MarshalJSON encodes the point back to a [timestamp, holder_count] pair.
func (p HoldersCountPoint) MarshalJSON() ([]byte, error) {
	return json.Marshal([]any{p.Timestamp, p.Count})
}
