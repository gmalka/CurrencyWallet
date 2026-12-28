package walletservice

import (
	"context"
	"uuid"

	"github.com/gmalka/currency-wallet/gw-currency-wallet/models"
	"github.com/shopspring/decimal"
)

//go:generate go tool mockgen -source=deps.go -destination=mocks_test.go -package=walletservice -typed

type Service interface {
	GetBalance(ctx context.Context, userID uuid.UUID) (map[string]decimal.Decimal, error)
	Deposit(ctx context.Context, userID uuid.UUID, currency string, amount decimal.Decimal) (map[string]decimal.Decimal, error)
	Withdraw(ctx context.Context, userID uuid.UUID, currency string, amount decimal.Decimal) (map[string]decimal.Decimal, error)
	GetExchangeRates(ctx context.Context) (map[string]float64, error)
	Exchange(ctx context.Context, userID uuid.UUID, currencyFrom, currencyTo string, amount decimal.Decimal) (map[string]decimal.Decimal, decimal.Decimal, error)
}

type WalletRepository interface {
	GetBalance(ctx context.Context, userID uuid.UUID) ([]models.Wallet, error)
	Deposit(ctx context.Context, userID uuid.UUID, currency string, amount decimal.Decimal) ([]models.Wallet, error)
	Withdraw(ctx context.Context, userID uuid.UUID, currency string, amount decimal.Decimal) ([]models.Wallet, error)
	Exchange(ctx context.Context, userID uuid.UUID, currencyFrom, currencyTo string, amountFrom, amountTo decimal.Decimal) ([]models.Wallet, error)
}

type ExchangeRateProvider interface {
	GetExchangeRates(ctx context.Context) (map[string]float64, error)
}

type EventPublisher interface {
	PublishEvent(ctx context.Context, event models.WalletEvent) error
}
