package types

import "github.com/JulianToledano/goingecko/v3/api/types"

type AssetPlatforms []Asset

type Asset struct {
	ID              string      `json:"id"`
	ChainIdentifier int64       `json:"chain_identifier"`
	Name            string      `json:"name"`
	ShortName       string      `json:"shortName"`
	NativeCoinId    string      `json:"native_coin_id"`
	Image           types.Image `json:"image"`
}
