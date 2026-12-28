package clickhouse

import (
	"context"
	"fmt"

	"github.com/ClickHouse/clickhouse-go/v2"
	"github.com/gmalka/currency-wallet/gw-analytics/models"
)

var intervals = map[string]string{
	"1m": "1 MINUTE",
	"5m": "5 MINUTE",
	"1h": "1 HOUR",
	"1d": "1 DAY",
	"1w": "1 WEEK",
}

const getAnalyticsQuery = `
	SELECT
		toDateTime(toStartOfInterval(created_at, INTERVAL %s, 'UTC'), 'UTC') AS period,
		count() AS total,
		sumMap(map(type, toUInt64(status = 'success'))) AS success_by_type,
		sumMap(map(type, toUInt64(status = 'failed'))) AS failed_by_type,
		avg(toUnixTimestamp64Micro(received_at) - toUnixTimestamp64Micro(created_at)) / 1000 AS avg_latency_ms,
		100 * countIf(status = 'failed') / count() AS error_rate_percent,
		100 * countIf(retry_count > 0) / count() AS retry_rate_percent,
		sum(retry_count) AS total_retries
	FROM wallet_events FINAL
	WHERE created_at >= @from AND created_at < @to
	GROUP BY period
	ORDER BY period`

func (r *EventRepository) GetAnalytics(ctx context.Context, req models.AnalyticsRequest) ([]models.AnalyticsPeriod, error) {
	query := fmt.Sprintf(getAnalyticsQuery, intervals[req.Interval])
	periods := make([]models.AnalyticsPeriod, 0)
	err := r.conn.Select(ctx, &periods, query,
		clickhouse.DateNamed("from", req.From.UTC(), clickhouse.MicroSeconds),
		clickhouse.DateNamed("to", req.To.UTC(), clickhouse.MicroSeconds),
	)
	if err != nil {
		return nil, fmt.Errorf("get wallet analytics from ClickHouse: %w", err)
	}
	return periods, nil
}
