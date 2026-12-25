package api

import (
	"context"
	"testing"

	"github.com/JulianToledano/goingecko/v3/api/types"
)

func TestMarketTellsNullFromZero(t *testing.T) {
	client := NewClient(&dictOptionTestClient{response: []byte(
		`[{"id":"new","current_price":1.5,"total_volume":0,"max_supply":null,"roi":null}]`)}, BaseURL)
	got, err := client.CoinsMarket(context.Background(), "usd")
	if err != nil {
		t.Fatal(err)
	}
	if got[0].ID != "new" || got[0].CurrentPrice != 1.5 || got[0].MaxSupply != 0 {
		t.Errorf("unexpected market: %+v", got[0])
	}
	for field, want := range map[string]bool{
		"id": true, "current_price": true, "total_volume": true, // zero is a value
		"max_supply": false, "roi": false, // null
		"market_cap": false, "unknown": false, // missing
	} {
		if has := got[0].Has(field); has != want {
			t.Errorf("Has(%s) = %t, want %t", field, has, want)
		}
	}
}

func TestCoinTellsNullFromZero(t *testing.T) {
	client := NewClient(&dictOptionTestClient{response: []byte(
		`{"market_data":{"current_price":{"usd":null,"eur":0,"sol":2},"ath":null,"max_supply":null,"total_supply":0}}`)}, BaseURL)
	got, err := client.CoinsId(context.Background(), "new")
	if err != nil {
		t.Fatal(err)
	}

	data := got.MarketData
	if data.Has("max_supply") || data.Has("ath") || !data.Has("total_supply") || !data.Has("current_price") {
		t.Errorf("wrong fields in market data: %+v", data)
	}
	price := data.CurrentPrice
	if price.Has("usd") || price.Has("btc") || !price.Has("eur") || !price.Has("sol") || price.Sol != 2 {
		t.Errorf("wrong currencies in price: %+v", price)
	}
	if data.Ath.Has("usd") || (types.PriceRates{Usd: 1}).Has("usd") {
		t.Error("values that were not decoded must have no fields")
	}
}

func TestSimplePricesLeaveNullsOut(t *testing.T) {
	client := NewClient(&dictOptionTestClient{response: []byte(
		`{"new":{"usd":null,"eur":0,"usd_24h_change":1.5},"empty":{},"none":null}`)}, BaseURL)
	prices, err := client.SimplePrice(context.Background(), "new", "usd,eur", false)
	if err != nil {
		t.Fatal(err)
	}
	tokens, err := client.SimpleTokenPrice(context.Background(), "ethereum", "new", "usd,eur")
	if err != nil {
		t.Fatal(err)
	}
	for name, values := range map[string]map[string]float64{"price": prices["new"], "token price": tokens["new"]} {
		if _, ok := values["usd"]; ok {
			t.Errorf("%s: a null value was returned", name)
		}
		if eur, ok := values["eur"]; !ok || eur != 0 {
			t.Errorf("%s: the zero value is missing", name)
		}
		if values["usd_24h_change"] != 1.5 {
			t.Errorf("%s: values = %v", name, values)
		}
	}
	if prices["empty"] == nil || prices["none"] != nil {
		t.Errorf("prices = %v", prices)
	}
}
