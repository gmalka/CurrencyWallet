package analyticsservice

import (
	"context"

	"github.com/gmalka/currency-wallet/gw-analytics/models"
)

//go:generate go tool mockgen -source=deps.go -destination=mocks_test.go -package=analyticsservice -typed

type EventRepository interface {
	SaveEvents(ctx context.Context, events []models.AnalyticsEvent) error
	GetAnalytics(ctx context.Context, req models.AnalyticsRequest) ([]models.AnalyticsPeriod, error)
}
