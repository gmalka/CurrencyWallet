package analyticsservice

import (
	"context"
	"time"

	"github.com/gmalka/currency-wallet/gw-analytics/models"
	"github.com/rs/zerolog/log"
)

const maxSaveRetries = 3

type AnalyticsService struct {
	repo EventRepository
}

func NewAnalyticsService(repo EventRepository) *AnalyticsService {
	return &AnalyticsService{repo: repo}
}

func (s *AnalyticsService) GetAnalytics(ctx context.Context, req models.AnalyticsRequest) ([]models.AnalyticsPeriod, error) {
	return s.repo.GetAnalytics(ctx, req)
}

func (s *AnalyticsService) SaveEvents(ctx context.Context, events []models.AnalyticsEvent) error {
	if len(events) == 0 {
		return nil
	}

	for attempt := 1; ; attempt++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		err := s.repo.SaveEvents(ctx, events)
		if err == nil {
			log.Info().Int("batch_size", len(events)).Msg("Processed wallet events")
			return nil
		}
		if attempt > maxSaveRetries {
			log.Error().Err(err).Int("attempt", attempt).Int("batch_size", len(events)).Msg("Failed to save analytics events")
			return err
		}

		log.Warn().Err(err).Int("attempt", attempt).Int("batch_size", len(events)).Msg("Retrying ClickHouse write in one second")
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Second):
		}
	}
}
