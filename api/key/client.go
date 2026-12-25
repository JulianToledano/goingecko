package key

import (
	"context"

	"github.com/JulianToledano/goingecko/v3/api/internal"
	"github.com/JulianToledano/goingecko/v3/api/key/types"
	geckohttp "github.com/JulianToledano/goingecko/v3/http"
)

type KeyClient struct {
	*internal.Client
}

func NewClient(c geckohttp.HttpClient, url string) *KeyClient {
	return &KeyClient{
		internal.NewClient(c, url),
	}
}

// Key allows you to monitor your account's API usage, including rate limits, monthly total credits
// and remaining credits.
//
// This is a Pro API endpoint.
func (c *KeyClient) Key(ctx context.Context) (*types.Key, error) {
	return internal.Get[types.Key](ctx, c, c.URL, nil, "/key")
}
