package types

type CoinInfo struct {
	ID     string `json:"id"`
	Symbol string `json:"symbol"`
	Name   string `json:"name"`
	// Platforms maps asset platform ids to contract addresses, returned when platforms are requested.
	Platforms map[string]string `json:"platforms"`
}
