package kafka

import (
	"context"

	"github.com/gmalka/currency-wallet/gw-notification/models"
)

type NotificationService interface {
	SaveOperations(ctx context.Context, events []models.WalletEvent) error
}
