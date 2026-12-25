package internal

import (
	"errors"
	"testing"
)

func TestPath(t *testing.T) {
	for segment, want := range map[string]string{
		"bitcoin":     "/coins/bitcoin/tickers",
		"0xa,0xb":     "/coins/0xa,0xb/tickers",
		"a/b?x=1#y":   "/coins/a%2Fb%3Fx=1%23y/tickers",
		"100%s":       "/coins/100%25s/tickers",
		"../exchange": "/coins/..%2Fexchange/tickers",
	} {
		got, err := Path("/coins/%s/tickers", segment)
		if err != nil {
			t.Errorf("Path(%q) error = %v", segment, err)
		}
		if got != want {
			t.Errorf("Path(%q) = %q, want %q", segment, got, want)
		}
	}
}

func TestPathRejectsInvalidSegments(t *testing.T) {
	for _, segment := range []string{"", ".", ".."} {
		if _, err := Path("/coins/%s/contract/%s", "ethereum", segment); !errors.Is(err, ErrInvalidPathParam) {
			t.Errorf("Path(%q) error = %v, want ErrInvalidPathParam", segment, err)
		}
	}
}
