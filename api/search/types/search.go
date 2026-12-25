package types

type Search struct {
	Coins      []Item     `json:"coins"`
	Exchanges  []Exchange `json:"exchanges"`
	Categories []Category `json:"categories"`
	Nfts       []Nft      `json:"nfts"`
	Rwas       []Rwa      `json:"rwas"`
	// Icos has only been seen empty, so the type of its elements is unknown.
	Icos []any `json:"icos"`
}

type Item struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	ApiSymbol     string `json:"api_symbol"`
	Symbol        string `json:"symbol"`
	MarketCapRank int64  `json:"market_cap_rank"`
	Thumb         string `json:"thumb"`
	Large         string `json:"large"`
}

type Exchange struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	MarketType string `json:"market_type"`
	Thumb      string `json:"thumb"`
	Large      string `json:"large"`
}

type Category struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type Nft struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Symbol string `json:"symbol"`
	Thumb  string `json:"thumb"`
}

// Rwa is a real world asset.
type Rwa struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Symbol    string `json:"symbol"`
	AssetType string `json:"asset_type"`
}
