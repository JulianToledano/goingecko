package types

// NetworksResponse is the response of the onchain networks list endpoint.
type NetworksResponse struct {
	Data  []Network `json:"data"`
	Links PageLinks `json:"links"`
}

// Network is a blockchain network supported by GeckoTerminal.
type Network struct {
	ID         string            `json:"id"`
	Type       string            `json:"type"`
	Attributes NetworkAttributes `json:"attributes"`
}

// NetworkAttributes holds the name of a network and its CoinGecko asset platform id.
type NetworkAttributes struct {
	Name                     string `json:"name"`
	CoingeckoAssetPlatformID string `json:"coingecko_asset_platform_id"`
}

// DexesResponse is the response of the DEXes list by network endpoint.
type DexesResponse struct {
	Data  []Dex     `json:"data"`
	Links PageLinks `json:"links"`
}

// Dex is a decentralized exchange supported by GeckoTerminal.
type Dex struct {
	ID         string        `json:"id"`
	Type       string        `json:"type"`
	Attributes DexAttributes `json:"attributes"`
}

// DexAttributes holds the name of a DEX.
type DexAttributes struct {
	Name string `json:"name"`
}
