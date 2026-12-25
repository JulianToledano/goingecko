package contract

import (
	"net/url"

	"github.com/JulianToledano/goingecko/v3/api/internal"
)

// ContractOption is an interface that extends internal.Option to provide
// contract-specific market chart options
type ContractOption interface {
	internal.Option

	IsMarketChartOption()
}

// WithIntervalOption returns a ContractOption that sets the interval parameter
// for market chart data requests
func WithIntervalOption(interval string) ContractOption {
	return intervalContractOption{interval}
}

// WithPrecisionOption returns a ContractOption that sets the precision parameter
// for market chart data requests
func WithPrecisionOption(precision string) ContractOption {
	return precisionContractOption{precision}
}

type (
	intervalContractOption  struct{ interval string }
	precisionContractOption struct{ precision string }
)

func (o intervalContractOption) Apply(v *url.Values) {
	v.Set("interval", o.interval)
}

func (o precisionContractOption) Apply(v *url.Values) {
	v.Set("precision", o.precision)
}

func (o intervalContractOption) IsMarketChartOption()  {}
func (o precisionContractOption) IsMarketChartOption() {}
