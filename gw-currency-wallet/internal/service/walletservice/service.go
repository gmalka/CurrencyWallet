package walletservice

import (
	"context"
	"net/http"
	"time"
	"uuid"

	"github.com/gmalka/currency-wallet/gw-currency-wallet/internal/errorcustom"
	"github.com/gmalka/currency-wallet/gw-currency-wallet/models"
	"github.com/rs/zerolog/log"
	"github.com/shopspring/decimal"
)

type WalletService struct {
	repo      WalletRepository
	rates     ExchangeRateProvider
	publisher EventPublisher
}

func NewWalletService(repo WalletRepository, rates ExchangeRateProvider, publisher EventPublisher) Service {
	service := &WalletService{
		repo:      repo,
		rates:     rates,
		publisher: publisher,
	}
	validation := &ValidationMiddleware{next: service}
	return &LoggingMiddleware{next: validation}
}

func (s *WalletService) GetBalance(ctx context.Context, userID uuid.UUID) (map[string]decimal.Decimal, error) {
	wallets, err := s.repo.GetBalance(ctx, userID)
	if err != nil {
		return nil, err
	}
	return balances(wallets), nil
}

func (s *WalletService) Deposit(ctx context.Context, userID uuid.UUID, currency string, amount decimal.Decimal) (balance map[string]decimal.Decimal, err error) {
	var retryCount uint32
	defer func(startedAt time.Time) {
		event := models.WalletEvent{
			TransactionID: uuid.New(),
			UserID:        userID,
			Type:          models.EventTypeDeposit,
			RetryCount:    retryCount,
			Amount:        amount,
			Currency:      currency,
			Status:        models.EventStatusFailed,
			CreatedAt:     startedAt,
		}
		if err == nil {
			event.Status = models.EventStatusSuccess
		}

		if publishErr := s.publisher.PublishEvent(ctx, event); publishErr != nil {
			log.Error().Err(publishErr).Str("transaction_id", event.TransactionID.String()).Msg("Failed to publish deposit")
		}
	}(time.Now().UTC())

	wallets, retryCount, err := retry(ctx, func() ([]models.Wallet, error) {
		rates, err := s.GetExchangeRates(ctx)
		if err != nil {
			return nil, err
		}
		if _, ok := rates[currency]; !ok {
			return nil, errorcustom.ErrInvalidCurrency.WithCode(http.StatusBadRequest)
		}
		return s.repo.Deposit(ctx, userID, currency, amount)
	})
	if err != nil {
		return nil, err
	}

	return balances(wallets), nil
}

func (s *WalletService) Withdraw(ctx context.Context, userID uuid.UUID, currency string, amount decimal.Decimal) (balance map[string]decimal.Decimal, err error) {
	var retryCount uint32
	defer func(startedAt time.Time) {
		event := models.WalletEvent{
			TransactionID: uuid.New(),
			UserID:        userID,
			Type:          models.EventTypeWithdraw,
			RetryCount:    retryCount,
			Amount:        amount,
			Currency:      currency,
			Status:        models.EventStatusFailed,
			CreatedAt:     startedAt,
		}
		if err == nil {
			event.Status = models.EventStatusSuccess
		}

		if publishErr := s.publisher.PublishEvent(ctx, event); publishErr != nil {
			log.Error().Err(publishErr).Str("transaction_id", event.TransactionID.String()).Msg("Failed to publish withdrawal")
		}
	}(time.Now().UTC())

	wallets, retryCount, err := retry(ctx, func() ([]models.Wallet, error) {
		return s.repo.Withdraw(ctx, userID, currency, amount)
	})
	if err != nil {
		return nil, err
	}

	return balances(wallets), nil
}

func (s *WalletService) GetExchangeRates(ctx context.Context) (map[string]float64, error) {
	return s.rates.GetExchangeRates(ctx)
}

func (s *WalletService) Exchange(ctx context.Context, userID uuid.UUID, currencyFrom, currencyTo string, amount decimal.Decimal) (balance map[string]decimal.Decimal, amountTo decimal.Decimal, err error) {
	var amountFrom decimal.Decimal
	var retryCount uint32
	defer func(startedAt time.Time) {
		event := models.WalletEvent{
			TransactionID: uuid.New(),
			UserID:        userID,
			Type:          models.EventTypeExchange,
			RetryCount:    retryCount,
			Amount:        amount,
			Currency:      currencyFrom,
			ToCurrency:    currencyTo,
			Status:        models.EventStatusFailed,
			CreatedAt:     startedAt,
		}
		if err == nil {
			event.Status = models.EventStatusSuccess
			event.Amount = amountFrom
			event.ToAmount = amountTo
		}

		if publishErr := s.publisher.PublishEvent(ctx, event); publishErr != nil {
			log.Error().Err(publishErr).Str("transaction_id", event.TransactionID.String()).Msg("Failed to publish exchange")
		}
	}(time.Now().UTC())

	wallets, retryCount, err := retry(ctx, func() ([]models.Wallet, error) {
		rates, err := s.GetExchangeRates(ctx)
		if err != nil {
			return nil, err
		}
		fromRate, fromOK := rates[currencyFrom]
		toRate, toOK := rates[currencyTo]
		if !fromOK || !toOK {
			return nil, errorcustom.ErrInvalidCurrency.WithCode(http.StatusBadRequest)
		}

		amountFrom, amountTo, err = calculateExchange(amount, decimal.NewFromFloat(fromRate), decimal.NewFromFloat(toRate))
		if err != nil {
			return nil, err
		}
		return s.repo.Exchange(ctx, userID, currencyFrom, currencyTo, amountFrom, amountTo)
	})
	if err != nil {
		return nil, decimal.Zero, err
	}

	return balances(wallets), amountTo, nil
}

func calculateExchange(amount, fromRate, toRate decimal.Decimal) (decimal.Decimal, decimal.Decimal, error) {
	if !fromRate.IsPositive() || !toRate.IsPositive() {
		return decimal.Zero, decimal.Zero, errorcustom.ErrExchangeUnavailable.WithCode(http.StatusServiceUnavailable)
	}

	// value = amount × toRate. Сначала умножаем, чтобы избежать промежуточного округления.
	value := amount.Mul(toRate)
	// Зачисление = value / fromRate. Усекаем до двух знаков после запятой.
	amountTo, _ := value.QuoRem(fromRate, amountScale)
	if !amountTo.IsPositive() {
		return decimal.Zero, decimal.Zero, errorcustom.ErrInvalidAmount.WithCode(http.StatusBadRequest)
	}

	// debitValue = amountTo × fromRate.
	debitValue := amountTo.Mul(fromRate)
	// Списание = debitValue / toRate. Сохраняем остаток для округления. Усекаем до двух знаков после запятой.
	amountFrom, remainder := debitValue.QuoRem(toRate, amountScale)
	if !remainder.IsZero() {
		// При ненулевом остатке округляем вверх прибавлением 0,01.
		amountFrom = amountFrom.Add(decimal.New(1, -amountScale))
	}
	return amountFrom, amountTo, nil
}

func balances(wallets []models.Wallet) map[string]decimal.Decimal {
	result := make(map[string]decimal.Decimal, len(wallets))
	for _, wallet := range wallets {
		result[wallet.Currency] = wallet.Balance
	}
	return result
}
