package onchain

import (
	"context"
	"fmt"
	"net/url"

	"github.com/JulianToledano/goingecko/v3/api/internal"
	"github.com/JulianToledano/goingecko/v3/api/onchain/types"
)

// topHoldersOption is an interface that extends internal.Option to provide options specific to the
// top token holders endpoint.
type topHoldersOption interface {
	internal.Option

	IsOnchainTopHoldersOption()
}

type topHoldersParam struct{ internal.Option }

func (topHoldersParam) IsOnchainTopHoldersOption() {}

// WithHolders returns a topHoldersOption that sets the number of top holders to return, any integer
// or "max". Maximum: 50, or 40 on Solana. Default: "10".
func WithHolders(holders string) topHoldersOption {
	return topHoldersParam{stringValue{"holders", holders}}
}

// WithIncludePnlDetails returns a topHoldersOption that includes the PnL details of the holders.
// Default: false.
func WithIncludePnlDetails(include bool) topHoldersOption {
	return topHoldersParam{boolValue{"include_pnl_details", include}}
}

// holdersChartOption is an interface that extends internal.Option to provide options specific to the
// historical token holders chart endpoint.
type holdersChartOption interface {
	internal.Option

	IsOnchainHoldersChartOption()
}

type holdersChartParam struct{ internal.Option }

func (holdersChartParam) IsOnchainHoldersChartOption() {}

// WithDays returns a holdersChartOption that sets the number of days of the chart.
// Valid values: "7" (all data), "30" (daily), "max" (weekly). Default: "7".
func WithDays(days string) holdersChartOption {
	return holdersChartParam{stringValue{"days", days}}
}

// OnchainTokenTopHolders allows you to query the top holders of a token by network and token address.
//
//	💼 Exclusive for Paid Plan subscribers (Analyst/Lite/Pro/Enterprise).
//
//	📘 Notes
//
//	    This data is in beta and only some networks are supported.
func (c *OnchainClient) OnchainTokenTopHolders(ctx context.Context, network, address string, options ...topHoldersOption) (*types.TopHoldersResponse, error) {
	params := url.Values{}
	applyOptions(params, options)

	return get[types.TopHoldersResponse](ctx, c, fmt.Sprintf("/networks/%s/tokens/%s/top_holders", network, address), params)
}

// OnchainTokenHoldersChart allows you to query the historical holder count of a token by network and
// token address.
//
//	💼 Exclusive for Paid Plan subscribers (Analyst/Lite/Pro/Enterprise).
//
//	📘 Notes
//
//	    This data is in beta and only some networks are supported.
func (c *OnchainClient) OnchainTokenHoldersChart(ctx context.Context, network, tokenAddress string, options ...holdersChartOption) (*types.HoldersChartResponse, error) {
	params := url.Values{}
	applyOptions(params, options)

	return get[types.HoldersChartResponse](ctx, c, fmt.Sprintf("/networks/%s/tokens/%s/holders_chart", network, tokenAddress), params)
}
