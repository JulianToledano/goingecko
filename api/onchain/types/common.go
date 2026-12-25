package types

import (
	"encoding/json"
	"fmt"
	"strconv"
)

// ResourceIdentifier identifies a related resource by its id and type.
type ResourceIdentifier struct {
	ID   string `json:"id"`
	Type string `json:"type"`
}

// Relationship points to a single related resource.
type Relationship struct {
	Data *ResourceIdentifier `json:"data"`
}

// RelationshipList points to several related resources.
type RelationshipList struct {
	Data []ResourceIdentifier `json:"data"`
}

// IntervalValues holds string-encoded values for the rolling time windows reported by the API.
// Endpoints only populate the windows they support, the rest are left empty.
type IntervalValues struct {
	M5  string `json:"m5"`
	M15 string `json:"m15"`
	M30 string `json:"m30"`
	H1  string `json:"h1"`
	H6  string `json:"h6"`
	H12 string `json:"h12"`
	H24 string `json:"h24"`
}

// TransactionCount holds the buy and sell activity of a pool for a time window.
type TransactionCount struct {
	Buys          int64 `json:"buys"`
	Sells         int64 `json:"sells"`
	Buyers        int64 `json:"buyers"`
	Sellers       int64 `json:"sellers"`
	UniqueTraders int64 `json:"unique_traders"`
}

// Transactions holds the transaction counts of a pool for each rolling time window.
type Transactions struct {
	M5  TransactionCount `json:"m5"`
	M15 TransactionCount `json:"m15"`
	M30 TransactionCount `json:"m30"`
	H1  TransactionCount `json:"h1"`
	H6  TransactionCount `json:"h6"`
	H24 TransactionCount `json:"h24"`
}

// LaunchpadDetails describes the graduation status of a bonding curve (launchpad) pool or token.
type LaunchpadDetails struct {
	GraduationPercentage           float64 `json:"graduation_percentage"`
	Completed                      bool    `json:"completed"`
	CompletedAt                    *string `json:"completed_at"`
	MigratedDestinationPoolAddress *string `json:"migrated_destination_pool_address"`
}

// TokenMeta describes a token in the meta section of chart responses.
type TokenMeta struct {
	Name            string  `json:"name"`
	Symbol          string  `json:"symbol"`
	CoingeckoCoinID *string `json:"coingecko_coin_id"`
	Address         string  `json:"address"`
}

// CursorMeta carries the cursor of the next page in cursor paginated responses.
// NextCursor is nil when there are no more pages.
type CursorMeta struct {
	NextCursor *string `json:"next_cursor"`
}

// HoneypotStatus reports whether a token is a honeypot. The API returns either a boolean
// or the string "unknown", booleans are decoded as HoneypotStatusTrue or HoneypotStatusFalse.
type HoneypotStatus string

const (
	HoneypotStatusTrue    HoneypotStatus = "true"
	HoneypotStatusFalse   HoneypotStatus = "false"
	HoneypotStatusUnknown HoneypotStatus = "unknown"
)

// UnmarshalJSON decodes a boolean or string honeypot value.
func (h *HoneypotStatus) UnmarshalJSON(b []byte) error {
	var v any
	if err := json.Unmarshal(b, &v); err != nil {
		return err
	}

	switch t := v.(type) {
	case nil:
		return nil
	case bool:
		*h = HoneypotStatus(strconv.FormatBool(t))
	case string:
		*h = HoneypotStatus(t)
	default:
		return fmt.Errorf("unexpected is_honeypot value: %s", b)
	}
	return nil
}

// MarshalJSON encodes the honeypot status back to the API representation.
func (h HoneypotStatus) MarshalJSON() ([]byte, error) {
	switch h {
	case HoneypotStatusTrue:
		return []byte("true"), nil
	case HoneypotStatusFalse:
		return []byte("false"), nil
	case "":
		return []byte("null"), nil
	default:
		return json.Marshal(string(h))
	}
}

// PageLinks holds the URLs of the other pages of a response. Prev and Next are nil when there is none.
type PageLinks struct {
	First string  `json:"first"`
	Prev  *string `json:"prev"`
	Next  *string `json:"next"`
	Last  string  `json:"last"`
}
