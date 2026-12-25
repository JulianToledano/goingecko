package api

import (
	"github.com/JulianToledano/goingecko/v3/api/internal"
)

var (
	// Version represents the CoinGecko API version used by this client
	Version = internal.Version
	// BaseURL is the base URL for the CoinGecko public API
	BaseURL = internal.BaseURL
	// ProBaseURL is the base URL for the CoinGecko Pro API which requires authentication
	ProBaseURL = internal.ProBaseURL
)

// ErrInvalidPathParam is returned when an id, address or other value that is part
// of the request path is empty, "." or "..".
var ErrInvalidPathParam = internal.ErrInvalidPathParam

// ErrNullResponse is returned when the API answers with a JSON null instead of an object.
var ErrNullResponse = internal.ErrNullResponse

// GeckoApiVersion returns the version of the CoinGecko API client library
func GeckoApiVersion() string {
	return internal.CoinGeckoAPIVersion
}
