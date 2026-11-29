package onchain

import (
	"context"
	"fmt"
	"net/url"

	"github.com/JulianToledano/goingecko/v3/api/internal"
	"github.com/JulianToledano/goingecko/v3/api/onchain/types"
)

// networksOption is an interface that extends internal.Option to provide options specific to the
// networks and DEXes list endpoints.
type networksOption interface {
	internal.Option

	IsOnchainNetworksOption()
}

// OnchainNetworks allows you to query all the networks supported by GeckoTerminal.
//
//	👍 Tips
//
//	    Use the returned network ids as the network param of the other onchain endpoints.
func (c *OnchainClient) OnchainNetworks(ctx context.Context, options ...networksOption) (*types.NetworksResponse, error) {
	params := url.Values{}
	applyOptions(params, options)

	return get[types.NetworksResponse](ctx, c, "/networks", params)
}

// OnchainNetworkDexes allows you to query all the DEXes supported by GeckoTerminal on a network.
//
//	👍 Tips
//
//	    Use the returned DEX ids as the dex param of OnchainDexPools or WithDexes.
func (c *OnchainClient) OnchainNetworkDexes(ctx context.Context, network string, options ...networksOption) (*types.DexesResponse, error) {
	params := url.Values{}
	applyOptions(params, options)

	return get[types.DexesResponse](ctx, c, fmt.Sprintf("/networks/%s/dexes", network), params)
}
