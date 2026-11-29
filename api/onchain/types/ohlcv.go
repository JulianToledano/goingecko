package types

// OHLCVResponse is the response of the pool and token OHLCV chart endpoints.
type OHLCVResponse struct {
	Data OHLCVData `json:"data"`
	Meta OHLCVMeta `json:"meta"`
}

// OHLCVData holds the OHLCV candles.
type OHLCVData struct {
	ID         string          `json:"id"`
	Type       string          `json:"type"`
	Attributes OHLCVAttributes `json:"attributes"`
}

// OHLCVAttributes holds the OHLCV candles. Each candle is
// [timestamp, open, high, low, close, volume], with the timestamp in unix seconds.
type OHLCVAttributes struct {
	OhlcvList [][]float64 `json:"ohlcv_list"`
}

// OHLCVMeta describes the base and quote tokens of the chart.
type OHLCVMeta struct {
	Base  *TokenMeta `json:"base"`
	Quote *TokenMeta `json:"quote"`
}
