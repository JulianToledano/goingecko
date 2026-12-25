package types

// Key is the plan and usage of the account that owns the API key.
type Key struct {
	Plan                      string `json:"plan"`
	RateLimitRequestPerMinute int64  `json:"rate_limit_request_per_minute"`
	MonthlyCallCredit         int64  `json:"monthly_call_credit"`
	// CurrentTotalMonthlyCalls and CurrentRemainingMonthlyCalls count the calls of all the API keys of the account.
	CurrentTotalMonthlyCalls     int64 `json:"current_total_monthly_calls"`
	CurrentRemainingMonthlyCalls int64 `json:"current_remaining_monthly_calls"`
	// The APIKey fields only apply to the API key used in the request.
	APIKeyRateLimitRequestPerMinute int64 `json:"api_key_rate_limit_request_per_minute"`
	APIKeyMonthlyCallCredit         int64 `json:"api_key_monthly_call_credit"`
	APIKeyCurrentTotalMonthlyCalls  int64 `json:"api_key_current_total_monthly_calls"`
}
