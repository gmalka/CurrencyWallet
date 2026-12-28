package notificationservice

import (
	"context"

	"github.com/gmalka/currency-wallet/gw-notification/models"
)

//go:generate go tool mockgen -source=deps.go -destination=mocks_test.go -package=notificationservice -typed

type OperationRepository interface {
	SaveOperations(ctx context.Context, events []models.WalletEvent) error
}
