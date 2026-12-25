package ping

import (
	"context"

	"github.com/JulianToledano/goingecko/v3/api/internal"
	"github.com/JulianToledano/goingecko/v3/api/ping/types"
	geckohttp "github.com/JulianToledano/goingecko/v3/http"
)

type PingClient struct {
	*internal.Client
}

func NewClient(c geckohttp.HttpClient, url string) *PingClient {
	return &PingClient{
		internal.NewClient(c, url),
	}
}

func (c *PingClient) Ping(ctx context.Context) (*types.Ping, error) {
	return internal.Get[types.Ping](ctx, c, c.URL, nil, "/ping")
}
