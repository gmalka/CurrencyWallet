package kafka

import (
	"context"

	"github.com/gmalka/currency-wallet/gw-analytics/models"
)

type AnalyticsService interface {
	SaveEvents(ctx context.Context, events []models.AnalyticsEvent) error
}
