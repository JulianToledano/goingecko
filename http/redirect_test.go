package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRedirectsDoNotForwardTheKeyToOtherHosts(t *testing.T) {
	const key = "secret"
	setKey := func(r *http.Request) { r.Header.Set("x-cg-pro-api-key", key) }
	customRedirects := 0
	custom := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error {
		customRedirects++
		return nil
	}}

	for name, client := range map[string]HttpClient{
		"default":       NewClient(WithApiHeaderFn[*Client](setKey)),
		"custom client": NewClient(WithApiHeaderFn[*Client](setKey), WithHttpClient[*Client](custom)),
		"rate limited":  NewRateLimitedClient(WithApiHeaderFn[*RateLimitedClient](setKey)),
	} {
		t.Run(name, func(t *testing.T) {
			var sameHost, otherHost http.Header
			other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				otherHost = r.Header
				_, _ = w.Write([]byte("{}"))
			}))
			defer other.Close()
			origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/ping" {
					http.Redirect(w, r, "/v3/ping", http.StatusFound)
					return
				}
				sameHost = r.Header
				http.Redirect(w, r, other.URL, http.StatusFound)
			}))
			defer origin.Close()

			if _, err := client.MakeReq(context.Background(), origin.URL+"/ping"); err != nil {
				t.Fatal(err)
			}
			if got := sameHost.Get("x-cg-pro-api-key"); got != key {
				t.Errorf("same host key = %q, want it to be kept", got)
			}
			if otherHost == nil {
				t.Fatal("the redirect to the other host was not followed")
			}
			for header, values := range otherHost {
				if strings.Contains(strings.Join(values, ","), key) {
					t.Errorf("header %s exposes the key to another host: %s", header, values)
				}
			}
		})
	}
	if customRedirects != 2 {
		t.Errorf("custom CheckRedirect called %d times, want 2", customRedirects)
	}
}
