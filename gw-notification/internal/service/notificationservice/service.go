package notificationservice

import (
	"context"
	"strings"
	"time"

	"github.com/gmalka/currency-wallet/gw-notification/models"
	"github.com/rs/zerolog/log"
)

const maxSaveRetries = 3

type NotificationService struct {
	repo      OperationRepository
	minAmount float64
}

func NewNotificationService(repo OperationRepository, minAmount float64) *NotificationService {
	return &NotificationService{repo: repo, minAmount: minAmount}
}

func (s *NotificationService) SaveOperations(ctx context.Context, events []models.WalletEvent) error {
	operations := make([]models.WalletEvent, 0, len(events))
	invalid := 0
	for _, event := range events {
		if strings.TrimSpace(event.TransactionID) == "" {
			invalid++
			log.Warn().Str("type", event.Type).Str("currency", event.Currency).Msg("Skipping wallet event without transaction_id")
			continue
		}
		if event.Status == models.EventStatusSuccess && event.Amount >= s.minAmount {
			operations = append(operations, event)
		}
	}
	if len(operations) > 0 {
		for attempt := 1; ; attempt++ {
			if err := ctx.Err(); err != nil {
				return err
			}

			err := s.repo.SaveOperations(ctx, operations)
			if err == nil {
				break
			}
			if attempt > maxSaveRetries {
				log.Error().Err(err).Int("attempt", attempt).Int("batch_size", len(operations)).Msg("Failed to save large operations")
				return err
			}

			log.Warn().Err(err).Int("attempt", attempt).Int("batch_size", len(operations)).Msg("Retrying MongoDB write in one second")
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(time.Second):
			}
		}
	}
	log.Info().
		Int("received", len(events)).
		Int("filtered_out", len(events)-len(operations)-invalid).
		Int("invalid", invalid).
		Int("processed", len(operations)).
		Msg("Processed wallet events")
	return nil
}
