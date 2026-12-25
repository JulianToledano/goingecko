package key

import (
	"context"
	"encoding/json"
	"fmt"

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
	resp, err := c.MakeReq(ctx, fmt.Sprintf("%s/key", c.URL))
	if err != nil {
		return nil, err
	}

	var data *types.Key
	err = json.Unmarshal(resp, &data)
	if err != nil {
		return nil, err
	}

	return data, nil
}
