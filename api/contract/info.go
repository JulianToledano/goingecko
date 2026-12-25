package contract

import (
	"context"
	"encoding/json"

	"github.com/JulianToledano/goingecko/v3/api/contract/types"
	"github.com/JulianToledano/goingecko/v3/api/internal"
)

func (c *ContractClient) ContractInfo(ctx context.Context, id, contractAddress string) (*types.ContractAddressInfo, error) {
	path, err := internal.Path("/%s/contract/%s", id, contractAddress)
	if err != nil {
		return nil, err
	}

	rUrl := c.contractUrl() + path
	resp, err := c.MakeReq(ctx, rUrl)
	if err != nil {
		return nil, err
	}

	var data *types.ContractAddressInfo
	err = json.Unmarshal(resp, &data)
	if err != nil {
		return nil, err
	}
	return data, nil
}
