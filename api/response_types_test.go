package api

import (
	"context"
	"testing"

	"github.com/JulianToledano/goingecko/v3/api/exchanges"
)

func TestExchangesListSendsStatus(t *testing.T) {
	httpClient := &dictOptionTestClient{response: []byte(`[]`)}
	if _, err := NewClient(httpClient, BaseURL).ExchangesList(context.Background(), exchanges.WithStatus("inactive")); err != nil {
		t.Fatal(err)
	}
	if want := BaseURL + "/exchanges/list?status=inactive"; httpClient.requestURL != want {
		t.Errorf("request URL = %s, want %s", httpClient.requestURL, want)
	}
}

// Status updates are objects, decoding them as strings failed the whole request.
func TestContractInfoDecodesStatusUpdatesAndIcoData(t *testing.T) {
	httpClient := &dictOptionTestClient{response: []byte(`{
		"status_updates": [{"category": "milestone", "project": {"id": "status"}}],
		"ico_data": {"links": {"web": "https://example.com"}, "total_raised": "8000000.0", "base_pre_sale_amount": 1.5}
	}`)}
	got, err := NewClient(httpClient, BaseURL).ContractInfo(context.Background(), "ethereum", "0x0")
	if err != nil {
		t.Fatal(err)
	}
	if len(got.StatusUpdates) != 1 || got.StatusUpdates[0].Project.ID != "status" {
		t.Errorf("status updates = %+v", got.StatusUpdates)
	}
	if got.IcoData.Links.Web != "https://example.com" {
		t.Errorf("ICO links = %+v", got.IcoData.Links)
	}
	if raised := got.IcoData.TotalRaised; raised == nil || raised.String() != "8000000.0" {
		t.Errorf("total raised = %v, want 8000000.0", raised)
	}
	if amount := got.IcoData.BasePreSaleAmount; amount == nil || amount.String() != "1.5" {
		t.Errorf("base pre sale amount = %v, want 1.5", amount)
	}
}

func TestDerivativesExchangesIdDecodesTickers(t *testing.T) {
	httpClient := &dictOptionTestClient{response: []byte(`{"tickers": [{"index_basis_percentage": -0.011, "last_traded": 1798191521}]}`)}
	got, err := NewClient(httpClient, BaseURL).DerivativesExchangesId(context.Background(), "binance_futures")
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Tickers) != 1 || got.Tickers[0].IndexBasisPercentage != -0.011 || got.Tickers[0].LastTraded != 1798191521 {
		t.Errorf("tickers = %+v", got.Tickers)
	}
}
