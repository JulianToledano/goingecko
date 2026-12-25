package api_test

import (
	"context"
	"fmt"

	"github.com/JulianToledano/goingecko/v3/api"
	"github.com/JulianToledano/goingecko/v3/api/coins"
)

// printClient prints the requested URLs instead of sending them.
type printClient struct{}

func (printClient) MakeReq(_ context.Context, url string) ([]byte, error) {
	fmt.Println(url)
	return []byte("[]"), nil
}

// The option types are exported, so that options can be built conditionally.
func ExampleClient_optionList() {
	client := api.NewClient(printClient{}, "https://example.com")
	category := "layer-1"

	options := []coins.MarketsOption{coins.WithPerPage(10)}
	if category != "" {
		options = append(options, coins.WithCategory(category))
	}
	options = append(options, api.WithURLParams(map[string]any{"locale": "en"}))

	if _, err := client.CoinsMarket(context.Background(), "usd", options...); err != nil {
		fmt.Println(err)
	}
	// Output: https://example.com/coins/markets?category=layer-1&locale=en&per_page=10&vs_currency=usd
}
