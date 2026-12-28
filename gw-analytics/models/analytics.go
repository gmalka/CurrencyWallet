package models

import "time"

type AnalyticsEvent struct {
	WalletEvent
	ReceivedAt time.Time
}

type AnalyticsRequest struct {
	From     time.Time `form:"from" binding:"required"`
	To       time.Time `form:"to" binding:"required,gtfield=From"`
	Interval string    `form:"interval" binding:"required,oneof=1m 5m 1h 1d 1w"`
}

type AnalyticsPeriod struct {
	Period           time.Time         `ch:"period" json:"period"`
	Total            uint64            `ch:"total" json:"total"`
	SuccessByType    map[string]uint64 `ch:"success_by_type" json:"success_by_type"`
	FailedByType     map[string]uint64 `ch:"failed_by_type" json:"failed_by_type"`
	AvgLatencyMS     float64           `ch:"avg_latency_ms" json:"avg_latency_ms"`
	ErrorRatePercent float64           `ch:"error_rate_percent" json:"error_rate_percent"`
	RetryRatePercent float64           `ch:"retry_rate_percent" json:"retry_rate_percent"`
	TotalRetries     uint64            `ch:"total_retries" json:"total_retries"`
}

type AnalyticsResponse struct {
	Periods []AnalyticsPeriod `json:"periods"`
}
