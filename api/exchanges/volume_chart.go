package exchanges

import (
	"context"
	"errors"
	"net/url"

	"github.com/JulianToledano/goingecko/v3/api/exchanges/types"
	"github.com/JulianToledano/goingecko/v3/api/internal"
)

// ExchangesIdVolumeChart allows you to query the historical volume chart data with time in UNIX and trading volume data in BTC based on exchange’s id.
//
//	📘 Notes
//
//	    You can use this endpoint to query the historical volume chart data of derivatives exchanges as well
//	    The exchange volume in the response is provided in BTC. To convert it to other currencies, please use /exchange_rates endpoint
//	    Data granularity is automatic (cannot be adjusted)
//	        1 day = 10-minutely
//	        7, 14 days = hourly
//	        30 days & above = daily
//	    Cache / Update Frequency: every 60 seconds for all the API plans
func (c *ExchangesClient) ExchangesIdVolumeChart(ctx context.Context, id, days string) ([]types.Volume, error) {
	if _, ok := types.VolumeChartValidDays[days]; !ok {
		return nil, errors.New("not valid day")
	}

	params := url.Values{}
	params.Add("days", days)

	return internal.GetValue[[]types.Volume](ctx, c, c.exchangesUrl(), params, "/%s/volume_chart", id)
}
