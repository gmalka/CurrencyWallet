package walletservice

import (
	"context"
	"net/http"
	"regexp"
	"uuid"

	"github.com/gmalka/currency-wallet/gw-currency-wallet/internal/errorcustom"
	"github.com/shopspring/decimal"
)

const amountScale = 2

var currencyPattern = regexp.MustCompile(`^[A-Z]{3}$`)

type ValidationMiddleware struct {
	next Service
}

func (m *ValidationMiddleware) GetBalance(ctx context.Context, userID uuid.UUID) (map[string]decimal.Decimal, error) {
	if userID == uuid.Nil() {
		return nil, errorcustom.ErrInvalidUserID.WithCode(http.StatusBadRequest)
	}
	return m.next.GetBalance(ctx, userID)
}

func (m *ValidationMiddleware) Deposit(ctx context.Context, userID uuid.UUID, currency string, amount decimal.Decimal) (map[string]decimal.Decimal, error) {
	amount = amount.RoundFloor(amountScale)
	if userID == uuid.Nil() {
		return nil, errorcustom.ErrInvalidUserID.WithCode(http.StatusBadRequest)
	}
	if !currencyPattern.MatchString(currency) {
		return nil, errorcustom.ErrInvalidCurrency.WithCode(http.StatusBadRequest)
	}
	if !amount.IsPositive() {
		return nil, errorcustom.ErrInvalidAmount.WithCode(http.StatusBadRequest)
	}
	return m.next.Deposit(ctx, userID, currency, amount)
}

func (m *ValidationMiddleware) Withdraw(ctx context.Context, userID uuid.UUID, currency string, amount decimal.Decimal) (map[string]decimal.Decimal, error) {
	amount = amount.RoundCeil(amountScale)
	if userID == uuid.Nil() {
		return nil, errorcustom.ErrInvalidUserID.WithCode(http.StatusBadRequest)
	}
	if !currencyPattern.MatchString(currency) {
		return nil, errorcustom.ErrInvalidCurrency.WithCode(http.StatusBadRequest)
	}
	if !amount.IsPositive() {
		return nil, errorcustom.ErrInvalidAmount.WithCode(http.StatusBadRequest)
	}
	return m.next.Withdraw(ctx, userID, currency, amount)
}

func (m *ValidationMiddleware) GetExchangeRates(ctx context.Context) (map[string]float64, error) {
	return m.next.GetExchangeRates(ctx)
}

func (m *ValidationMiddleware) Exchange(ctx context.Context, userID uuid.UUID, currencyFrom, currencyTo string, amount decimal.Decimal) (map[string]decimal.Decimal, decimal.Decimal, error) {
	amount = amount.Truncate(amountScale)
	if currencyFrom == currencyTo || !currencyPattern.MatchString(currencyTo) {
		return nil, decimal.Zero, errorcustom.ErrInvalidCurrency.WithCode(http.StatusBadRequest)
	}
	if userID == uuid.Nil() {
		return nil, decimal.Zero, errorcustom.ErrInvalidUserID.WithCode(http.StatusBadRequest)
	}
	if !currencyPattern.MatchString(currencyFrom) {
		return nil, decimal.Zero, errorcustom.ErrInvalidCurrency.WithCode(http.StatusBadRequest)
	}
	if !amount.IsPositive() {
		return nil, decimal.Zero, errorcustom.ErrInvalidAmount.WithCode(http.StatusBadRequest)
	}
	return m.next.Exchange(ctx, userID, currencyFrom, currencyTo, amount)
}
