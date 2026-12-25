package contract

import (
	"context"

	"github.com/JulianToledano/goingecko/v3/api/contract/types"
	"github.com/JulianToledano/goingecko/v3/api/internal"
)

func (c *ContractClient) ContractInfo(ctx context.Context, id, contractAddress string) (*types.ContractAddressInfo, error) {
	return internal.Get[types.ContractAddressInfo](ctx, c, c.contractUrl(), nil, "/%s/contract/%s", id, contractAddress)
}
