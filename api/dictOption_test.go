package api

import (
	"context"
	"net/url"
	"testing"

	"github.com/JulianToledano/goingecko/v3/api/coins"
	"github.com/JulianToledano/goingecko/v3/api/onchain"
)

type dictOptionTestClient struct {
	requestURL string
	response   []byte
}

func (c *dictOptionTestClient) MakeReq(_ context.Context, requestURL string) ([]byte, error) {
	c.requestURL = requestURL
	return c.response, nil
}

func TestWithURLParams(t *testing.T) {
	params := url.Values{}

	WithURLParams(map[string]any{
		"page":      2,
		"sparkline": true,
		"precision": "full",
	}).Apply(&params)

	if got := params.Get("page"); got != "2" {
		t.Fatalf("page = %q, want %q", got, "2")
	}
	if got := params.Get("sparkline"); got != "true" {
		t.Fatalf("sparkline = %q, want %q", got, "true")
	}
	if got := params.Get("precision"); got != "full" {
		t.Fatalf("precision = %q, want %q", got, "full")
	}
}

func TestWithURLParamsAppliesToRealRequest(t *testing.T) {
	httpClient := &dictOptionTestClient{
		response: []byte(`[]`),
	}
	c := NewClient(httpClient, "https://api.coingecko.com/api/v3")

	_, err := c.CoinsMarket(context.Background(), "usd", WithURLParams(map[string]any{
		"per_page":  25,
		"threshold": 1.5,
		"sparkline": true,
		"order":     "market_cap_desc",
	}))
	if err != nil {
		t.Fatalf("CoinsMarket() error = %v", err)
	}

	requestURL, err := url.Parse(httpClient.requestURL)
	if err != nil {
		t.Fatalf("url.Parse() error = %v", err)
	}
	if requestURL.Path != "/api/v3/coins/markets" {
		t.Fatalf("request path = %q, want /api/v3/coins/markets", requestURL.Path)
	}

	query := requestURL.Query()
	if got := query.Get("vs_currency"); got != "usd" {
		t.Errorf("vs_currency = %q, want usd", got)
	}
	if got := query.Get("per_page"); got != "25" {
		t.Errorf("per_page = %q, want 25", got)
	}
	if got := query.Get("threshold"); got != "1.5" {
		t.Errorf("threshold = %q, want 1.5", got)
	}
	if got := query.Get("sparkline"); got != "true" {
		t.Errorf("sparkline = %q, want true", got)
	}
	if got := query.Get("order"); got != "market_cap_desc" {
		t.Errorf("order = %q, want market_cap_desc", got)
	}
}

func TestWithURLParamsAppliesToOnchainRequest(t *testing.T) {
	httpClient := &dictOptionTestClient{
		response: []byte(`{"data":[]}`),
	}
	c := NewClient(httpClient, "https://api.coingecko.com/api/v3")

	_, err := c.OnchainNetworkPools(context.Background(), "eth",
		onchain.WithSort("h24_volume_usd_desc"),
		WithURLParams(map[string]any{
			"page":                      3,
			"include_gt_community_data": false,
		}),
	)
	if err != nil {
		t.Fatalf("OnchainNetworkPools() error = %v", err)
	}

	requestURL, err := url.Parse(httpClient.requestURL)
	if err != nil {
		t.Fatalf("url.Parse() error = %v", err)
	}
	if requestURL.Path != "/api/v3/onchain/networks/eth/pools" {
		t.Fatalf("request path = %q, want /api/v3/onchain/networks/eth/pools", requestURL.Path)
	}

	query := requestURL.Query()
	if got := query.Get("sort"); got != "h24_volume_usd_desc" {
		t.Errorf("sort = %q, want h24_volume_usd_desc", got)
	}
	if got := query.Get("page"); got != "3" {
		t.Errorf("page = %q, want 3", got)
	}
	if got := query.Get("include_gt_community_data"); got != "false" {
		t.Errorf("include_gt_community_data = %q, want false", got)
	}
}

func TestWithURLParamsJoinsListValues(t *testing.T) {
	tests := []struct {
		name  string
		value any
		want  string
	}{
		{name: "string slice", value: []string{"bitcoin", "ethereum"}, want: "bitcoin,ethereum"},
		{name: "single element", value: []string{"bitcoin"}, want: "bitcoin"},
		{name: "empty slice", value: []string{}, want: ""},
		{name: "int slice", value: []int{1, 7, 30}, want: "1,7,30"},
		{name: "any slice", value: []any{"1h", 24}, want: "1h,24"},
		{name: "array", value: [2]string{"usd", "eur"}, want: "usd,eur"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			params := url.Values{}
			WithURLParams(map[string]any{"ids": tt.value}).Apply(&params)

			if got := params["ids"]; len(got) != 1 || got[0] != tt.want {
				t.Fatalf("ids = %q, want [%q]", got, tt.want)
			}
		})
	}
}

func TestWithURLParamsListValuesMatchTypedOptions(t *testing.T) {
	ids := []string{"bitcoin", "ethereum"}
	intervals := []string{"1h", "24h", "7d"}

	typedClient := &dictOptionTestClient{response: []byte(`[]`)}
	_, err := NewClient(typedClient, "https://api.coingecko.com/api/v3").CoinsMarket(context.Background(), "usd",
		coins.WithIDs(ids),
		coins.WithPriceChangePercentage(intervals),
	)
	if err != nil {
		t.Fatalf("CoinsMarket() with typed options error = %v", err)
	}

	dictClient := &dictOptionTestClient{response: []byte(`[]`)}
	_, err = NewClient(dictClient, "https://api.coingecko.com/api/v3").CoinsMarket(context.Background(), "usd",
		WithURLParams(map[string]any{
			"ids":                     ids,
			"price_change_percentage": intervals,
		}),
	)
	if err != nil {
		t.Fatalf("CoinsMarket() with WithURLParams error = %v", err)
	}

	typedURL, err := url.Parse(typedClient.requestURL)
	if err != nil {
		t.Fatalf("url.Parse() error = %v", err)
	}
	dictURL, err := url.Parse(dictClient.requestURL)
	if err != nil {
		t.Fatalf("url.Parse() error = %v", err)
	}

	typedQuery, dictQuery := typedURL.Query(), dictURL.Query()
	if got := dictQuery.Get("ids"); got != "bitcoin,ethereum" {
		t.Errorf("ids = %q, want bitcoin,ethereum", got)
	}
	for _, key := range []string{"ids", "price_change_percentage"} {
		if got, want := dictQuery.Get(key), typedQuery.Get(key); got != want {
			t.Errorf("%s = %q, want %q (as sent by the typed option)", key, got, want)
		}
	}
}
