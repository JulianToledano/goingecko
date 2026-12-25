package redirect

import (
	"net/http"
	"testing"
)

func TestClientRemovesSecretsWhenLeavingTheOrigin(t *testing.T) {
	for _, tt := range []struct {
		origin, target string
		wantKept       bool
	}{
		{"https://api.test/a", "https://api.test/b", true},
		{"http://api.test/a", "https://api.test/a", true},
		{"https://api.test/a", "http://api.test/a", false},
		{"https://api.test/a", "https://other.test/a", false},
		{"https://api.test/a", "https://sub.api.test/a", false},
		{"https://api.test/a", "https://api.test:8443/a", false},
	} {
		origin, _ := http.NewRequest(http.MethodGet, tt.origin, nil)
		target, _ := http.NewRequest(http.MethodGet, tt.target, nil)
		target.Header.Set("X-Key", "secret")
		target.Header.Set("X-Other", "1")

		if err := Client(nil, "x-key").CheckRedirect(target, []*http.Request{origin}); err != nil {
			t.Fatal(err)
		}
		if kept := target.Header.Get("X-Key") != ""; kept != tt.wantKept {
			t.Errorf("%s to %s: key kept = %t, want %t", tt.origin, tt.target, kept, tt.wantKept)
		}
		if target.Header.Get("X-Other") == "" {
			t.Errorf("%s to %s: other headers must be kept", tt.origin, tt.target)
		}
	}
}

func TestClientLimitsRedirects(t *testing.T) {
	req, _ := http.NewRequest(http.MethodGet, "https://api.test", nil)
	via := make([]*http.Request, maxRedirects)
	for i := range via {
		via[i] = req
	}
	if err := Client(nil).CheckRedirect(req, via); err == nil {
		t.Error("expected an error after 10 redirects")
	}
	if http.DefaultClient.CheckRedirect != nil {
		t.Error("the original client was modified")
	}
}
