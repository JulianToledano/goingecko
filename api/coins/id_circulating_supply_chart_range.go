package coins

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"

	"github.com/JulianToledano/goingecko/v3/api/coins/types"
	"github.com/JulianToledano/goingecko/v3/api/internal"
)

// CoinsIdCirculatingSupplyChartRange allows you to query historical circulating supply of a coin within a time range.
//
// This is an Enterprise API endpoint.
func (c *CoinsClient) CoinsIdCirculatingSupplyChartRange(ctx context.Context, id, from, to string) (*types.SupplyChart, error) {
	params := url.Values{}
	params.Add("from", from)
	params.Add("to", to)

	path, err := internal.Path("/%s/circulating_supply_chart/range", id)
	if err != nil {
		return nil, err
	}

	rUrl := fmt.Sprintf("%s%s?%s", c.coinsUrl(), path, params.Encode())
	resp, err := c.MakeReq(ctx, rUrl)
	if err != nil {
		return nil, err
	}

	var data *types.SupplyChart
	err = json.Unmarshal(resp, &data)
	if err != nil {
		return nil, err
	}

	return data, nil
}
