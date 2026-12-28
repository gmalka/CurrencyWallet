package exchangeservice

import (
	"context"

	"github.com/gmalka/currency-wallet/gw-exchanger/internal/models"
)

//go:generate go tool mockgen -source=deps.go -destination=mocks_test.go -package=exchangeservice -typed

type Service interface {
	GetExchangeRates(ctx context.Context) (map[string]float64, error)
}

type ExchangeRepository interface {
	GetExchangeRates(ctx context.Context) ([]models.Exchange, error)
}
