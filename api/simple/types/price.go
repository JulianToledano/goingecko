package types

import "github.com/JulianToledano/goingecko/v3/api/internal"

type (
	Price map[string]PriceValues
	// PriceValues has the values of a coin by currency, or by field, such as "usd_market_cap". Values
	// that the API returns as null are left out, check them with `value, ok := values["usd"]`.
	PriceValues map[string]float64
)

// UnmarshalJSON implements json.Unmarshaler.
func (v *PriceValues) UnmarshalJSON(data []byte) error {
	values, err := internal.DecodeWithoutNulls(data)
	if err != nil {
		return err
	}
	*v = values
	return nil
}
