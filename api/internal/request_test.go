package internal

import (
	"context"
	"errors"
	"net/url"
	"testing"
)

// fakeClient answers every request with its body and keeps the last URL.
type fakeClient struct {
	body string
	url  string
}

func (c *fakeClient) MakeReq(_ context.Context, url string) ([]byte, error) {
	c.url = url
	return []byte(c.body), nil
}

type coin struct {
	ID string `json:"id"`
}

func TestGet(t *testing.T) {
	client := &fakeClient{body: `{"id":"bitcoin"}`}
	for _, tt := range []struct {
		params url.Values
		want   string
	}{
		{nil, "http://api/coins/bitcoin"},
		{url.Values{}, "http://api/coins/bitcoin"},
		{url.Values{"tickers": {"false"}}, "http://api/coins/bitcoin?tickers=false"},
	} {
		got, err := Get[coin](context.Background(), client, "http://api", tt.params, "/coins/%s", "bitcoin")
		if err != nil {
			t.Fatal(err)
		}
		if got.ID != "bitcoin" {
			t.Errorf("id = %q, want bitcoin", got.ID)
		}
		if client.url != tt.want {
			t.Errorf("url = %s, want %s", client.url, tt.want)
		}
	}
}

func TestNullResponses(t *testing.T) {
	client := &fakeClient{body: "null"}

	if got, err := Get[coin](context.Background(), client, "http://api", nil, "/coins"); got != nil || !errors.Is(err, ErrNullResponse) {
		t.Errorf("Get() = %v, %v, want ErrNullResponse", got, err)
	}
	if got, err := GetValue[[]coin](context.Background(), client, "http://api", nil, "/coins"); len(got) != 0 || err != nil {
		t.Errorf("GetValue() = %v, %v, want an empty list", got, err)
	}
}

func TestGetRejectsInvalidPathsWithoutARequest(t *testing.T) {
	client := &fakeClient{body: "{}"}
	if _, err := Get[coin](context.Background(), client, "http://api", nil, "/coins/%s", ""); !errors.Is(err, ErrInvalidPathParam) {
		t.Errorf("error = %v, want ErrInvalidPathParam", err)
	}
	if client.url != "" {
		t.Errorf("unexpected request to %s", client.url)
	}
}
