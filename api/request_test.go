package api

import (
	"context"
	"errors"
	"testing"
)

type recordingClient struct{ urls []string }

func (c *recordingClient) MakeReq(_ context.Context, url string) ([]byte, error) {
	c.urls = append(c.urls, url)
	return []byte("{}"), nil
}

func TestCoinsIdMarketChartLeavesIntervalToTheAPI(t *testing.T) {
	rec := &recordingClient{}
	if _, err := NewClient(rec, "http://example.test").CoinsIdMarketChart(context.Background(), "bitcoin", "usd", "1"); err != nil {
		t.Fatal(err)
	}
	if want := "http://example.test/coins/bitcoin/market_chart?days=1&vs_currency=usd"; rec.urls[0] != want {
		t.Errorf("requested %q, want %q", rec.urls[0], want)
	}
}

func TestPathParams(t *testing.T) {
	ctx := context.Background()
	rec := &recordingClient{}
	c := NewClient(rec, "http://example.test")

	for name, call := range map[string]func(id string) error{
		"/coins/a%2Fb%3Fc?": func(id string) error { _, err := c.CoinsId(ctx, id); return err },
		"/nfts/eth/contract/a%2Fb%3Fc": func(id string) error {
			_, err := c.NftsContract(ctx, "eth", id)
			return err
		},
		"/onchain/networks/eth/tokens/a%2Fb%3Fc": func(id string) error {
			_, err := c.OnchainToken(ctx, "eth", id)
			return err
		},
	} {
		rec.urls = nil
		if err := call("a/b?c"); err != nil {
			t.Fatal(err)
		}
		if want := "http://example.test" + name; rec.urls[0] != want {
			t.Errorf("requested %q, want %q", rec.urls[0], want)
		}
		if err := call(""); !errors.Is(err, ErrInvalidPathParam) {
			t.Errorf("%s: empty id error = %v, want ErrInvalidPathParam", name, err)
		}
		if len(rec.urls) != 1 {
			t.Errorf("%s: a request was sent for an empty id", name)
		}
	}
}
