package onchain

import (
	"context"
	"net/url"

	"github.com/JulianToledano/goingecko/v3/api/internal"
	"github.com/JulianToledano/goingecko/v3/api/onchain/types"
)

// WalletBalancesOption is an interface that extends internal.Option to provide options specific to the
// token balances by wallet address endpoint.
type WalletBalancesOption interface {
	internal.Option

	IsOnchainWalletBalancesOption()
}

type walletBalancesParam struct{ internal.Option }

func (walletBalancesParam) IsOnchainWalletBalancesOption() {}

// WithTokenType returns a WalletBalancesOption that filters holdings by token type.
// Valid values: "native", "non_native". Omit it to return both.
func WithTokenType(tokenType string) WalletBalancesOption {
	return walletBalancesParam{stringValue{"token_type", tokenType}}
}

// WithValueUsdMin returns a WalletBalancesOption that sets the minimum holding value in USD.
func WithValueUsdMin(value float64) WalletBalancesOption {
	return walletBalancesParam{floatValue{"value_usd_min", value}}
}

// WalletTransfersOption is an interface that extends internal.Option to provide options specific to the
// token transfers by wallet address endpoint.
type WalletTransfersOption interface {
	internal.Option

	IsOnchainWalletTransfersOption()
}

type walletTransfersParam struct{ internal.Option }

func (walletTransfersParam) IsOnchainWalletTransfersOption() {}

// WithDirection returns a WalletTransfersOption that filters transfers by direction, relative to the
// queried wallet. Valid values: "in", "out". Omit it to return both.
func WithDirection(direction string) WalletTransfersOption {
	return walletTransfersParam{stringValue{"direction", direction}}
}

// WalletTradesOption is an interface that extends internal.Option to provide options specific to the
// trades by wallet address endpoint.
type WalletTradesOption interface {
	internal.Option

	IsOnchainWalletTradesOption()
}

// WalletPnlOption is an interface that extends internal.Option to provide options specific to the
// PnL by wallet address endpoint.
type WalletPnlOption interface {
	internal.Option

	IsOnchainWalletPnlOption()
}

// OnchainWalletBalances allows you to query the token balances of a wallet across networks.
//
//	💼 Exclusive for Paid Plan subscribers (Analyst/Lite/Pro/Enterprise).
//
//	📘 Notes
//
//	    TotalValueUsd and TotalHoldings only count the requested networks and filtered holdings.
//	    Balance is nil when the token cannot be resolved, fall back to BalanceRaw / 10^Decimals.
func (c *OnchainClient) OnchainWalletBalances(ctx context.Context, address string, networks []string, options ...WalletBalancesOption) (*types.WalletBalancesResponse, error) {
	params := url.Values{}
	params.Set("networks", joinList(networks))
	applyOptions(params, options)

	return get[types.WalletBalancesResponse](ctx, c, params, "/wallets/%s/balances", address)
}

// OnchainWalletTransfers allows you to query the token transfers of a wallet on a network.
//
//	💼 Exclusive for Paid Plan subscribers (Analyst/Lite/Pro/Enterprise).
//
//	📘 Notes
//
//	    Native token transfers are not supported yet.
//	    Amount is nil when the token cannot be resolved, fall back to AmountRaw / 10^Decimals.
//	    Paginate by passing Meta.NextCursor to WithCursor, it is nil on the last page.
func (c *OnchainClient) OnchainWalletTransfers(ctx context.Context, network, address string, options ...WalletTransfersOption) (*types.WalletTransfersResponse, error) {
	params := url.Values{}
	applyOptions(params, options)

	return get[types.WalletTransfersResponse](ctx, c, params, "/networks/%s/wallets/%s/transfers", network, address)
}

// OnchainWalletTrades allows you to query the DEX trades of a wallet on a network.
//
//	💼 Exclusive for Paid Plan subscribers (Analyst/Lite/Pro/Enterprise).
//
//	📘 Notes
//
//	    Without WithTimeRange the most recent 7 days are returned, the window cannot exceed 30 days.
//	    Paginate by passing Meta.NextCursor to WithCursor, it is nil on the last page.
func (c *OnchainClient) OnchainWalletTrades(ctx context.Context, network, address string, options ...WalletTradesOption) (*types.TradesResponse, error) {
	params := url.Values{}
	applyOptions(params, options)

	return get[types.TradesResponse](ctx, c, params, "/networks/%s/wallets/%s/trades", network, address)
}

// OnchainWalletPnl allows you to query the PnL of a wallet across networks.
//
//	💼 Exclusive for Paid Plan subscribers (Analyst/Lite/Pro/Enterprise).
//
//	📘 Notes
//
//	    All the networks of a request must belong to the same VM family (e.g. EVM), otherwise the
//	    API returns a 400.
func (c *OnchainClient) OnchainWalletPnl(ctx context.Context, address string, networks []string, options ...WalletPnlOption) (*types.WalletPnlResponse, error) {
	params := url.Values{}
	params.Set("networks", joinList(networks))
	applyOptions(params, options)

	return get[types.WalletPnlResponse](ctx, c, params, "/wallets/%s/pnl", address)
}
