package analyticsservice

import (
	"context"
	"strings"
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
	valid := make([]models.AnalyticsEvent, 0, len(events))
	for _, event := range events {
		if strings.TrimSpace(event.TransactionID) == "" {
			log.Warn().Str("type", event.Type).Str("currency", event.Currency).Msg("Skipping wallet event without transaction_id")
			continue
		}
		valid = append(valid, event)
	}
	if len(valid) == 0 {
		return nil
	}

	for attempt := 1; ; attempt++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		err := s.repo.SaveEvents(ctx, valid)
		if err == nil {
			log.Info().Int("received", len(events)).Int("processed", len(valid)).Msg("Processed wallet events")
			return nil
		}
		if attempt > maxSaveRetries {
			log.Error().Err(err).Int("attempt", attempt).Int("batch_size", len(valid)).Msg("Failed to save analytics events")
			return err
		}

		log.Warn().Err(err).Int("attempt", attempt).Int("batch_size", len(valid)).Msg("Retrying ClickHouse write in one second")
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Second):
		}
	}
}
