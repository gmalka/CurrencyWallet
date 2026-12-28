package http

import (
	"context"

	"github.com/gmalka/currency-wallet/gw-analytics/models"
)

type AnalyticsService interface {
	GetAnalytics(ctx context.Context, req models.AnalyticsRequest) ([]models.AnalyticsPeriod, error)
}
