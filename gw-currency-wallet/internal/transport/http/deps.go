package http

import (
	"context"
	"uuid"

	"github.com/gmalka/currency-wallet/gw-currency-wallet/models"
	"github.com/shopspring/decimal"
)

type TokenValidator interface {
	ValidateAccessToken(raw string) (uuid.UUID, error)
}

type UserService interface {
	Register(ctx context.Context, username, email, password string) error
	Login(ctx context.Context, username, password string) (models.TokenPair, error)
	Refresh(ctx context.Context, refreshToken string) (models.TokenPair, error)
}

type WalletService interface {
	GetBalance(ctx context.Context, userID uuid.UUID) (map[string]decimal.Decimal, error)
	Deposit(ctx context.Context, userID uuid.UUID, currency string, amount decimal.Decimal) (map[string]decimal.Decimal, error)
	Withdraw(ctx context.Context, userID uuid.UUID, currency string, amount decimal.Decimal) (map[string]decimal.Decimal, error)
	GetExchangeRates(ctx context.Context) (map[string]float64, error)
	Exchange(ctx context.Context, userID uuid.UUID, currencyFrom, currencyTo string, amount decimal.Decimal) (map[string]decimal.Decimal, decimal.Decimal, error)
}
