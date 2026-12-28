package walletservice

import (
	"context"
	"time"
	"uuid"

	"github.com/gmalka/currency-wallet/gw-currency-wallet/models"
	"github.com/rs/zerolog/log"
	"github.com/shopspring/decimal"
)

type LoggingMiddleware struct {
	next Service
}

func (m *LoggingMiddleware) GetBalance(ctx context.Context, userID uuid.UUID) (balance map[string]decimal.Decimal, err error) {
	start := time.Now()
	defer func() {
		request := map[string]any{"user_id": userID.String()}
		logger := log.Logger.With().
			Str("service", "WalletService").
			Str("method", "wallet.getBalance").
			Interface("request", request).
			Str("took", time.Since(start).String()).
			Logger()
		if err != nil {
			logger.Error().Err(err).Interface("response", nil).Msg("call wallet.getBalance")
			return
		}
		logger.Info().Interface("response", models.BalanceResponse{Balance: balance}).Msg("call wallet.getBalance")
	}()
	return m.next.GetBalance(ctx, userID)
}

func (m *LoggingMiddleware) Deposit(ctx context.Context, userID uuid.UUID, currency string, amount decimal.Decimal) (balance map[string]decimal.Decimal, err error) {
	start := time.Now()
	defer func() {
		request := map[string]any{"user_id": userID.String(), "currency": currency, "amount": amount}
		logger := log.Logger.With().
			Str("service", "WalletService").
			Str("method", "wallet.deposit").
			Interface("request", request).
			Str("took", time.Since(start).String()).
			Logger()
		if err != nil {
			logger.Error().Err(err).Interface("response", nil).Msg("call wallet.deposit")
			return
		}
		logger.Info().Interface("response", models.BalanceResponse{Balance: balance}).Msg("call wallet.deposit")
	}()
	return m.next.Deposit(ctx, userID, currency, amount)
}

func (m *LoggingMiddleware) Withdraw(ctx context.Context, userID uuid.UUID, currency string, amount decimal.Decimal) (balance map[string]decimal.Decimal, err error) {
	start := time.Now()
	defer func() {
		request := map[string]any{"user_id": userID.String(), "currency": currency, "amount": amount}
		logger := log.Logger.With().
			Str("service", "WalletService").
			Str("method", "wallet.withdraw").
			Interface("request", request).
			Str("took", time.Since(start).String()).
			Logger()
		if err != nil {
			logger.Error().Err(err).Interface("response", nil).Msg("call wallet.withdraw")
			return
		}
		logger.Info().Interface("response", models.BalanceResponse{Balance: balance}).Msg("call wallet.withdraw")
	}()
	return m.next.Withdraw(ctx, userID, currency, amount)
}

func (m *LoggingMiddleware) GetExchangeRates(ctx context.Context) (rates map[string]float64, err error) {
	start := time.Now()
	defer func() {
		logger := log.Logger.With().
			Str("service", "WalletService").
			Str("method", "wallet.getExchangeRates").
			Interface("request", nil).
			Str("took", time.Since(start).String()).
			Logger()
		if err != nil {
			logger.Error().Err(err).Interface("response", nil).Msg("call wallet.getExchangeRates")
			return
		}
		logger.Info().Interface("response", models.RatesResponse{Rates: rates}).Msg("call wallet.getExchangeRates")
	}()
	return m.next.GetExchangeRates(ctx)
}

func (m *LoggingMiddleware) Exchange(ctx context.Context, userID uuid.UUID, currencyFrom, currencyTo string, amount decimal.Decimal) (balance map[string]decimal.Decimal, amountTo decimal.Decimal, err error) {
	start := time.Now()
	defer func() {
		request := map[string]any{
			"user_id":       userID.String(),
			"from_currency": currencyFrom,
			"to_currency":   currencyTo,
			"amount":        amount,
		}
		response := map[string]any{"new_balance": balance, "exchanged_amount": amountTo}
		logger := log.Logger.With().
			Str("service", "WalletService").
			Str("method", "wallet.exchange").
			Interface("request", request).
			Str("took", time.Since(start).String()).
			Logger()
		if err != nil {
			logger.Error().Err(err).Interface("response", nil).Msg("call wallet.exchange")
			return
		}
		logger.Info().Interface("response", response).Msg("call wallet.exchange")
	}()
	return m.next.Exchange(ctx, userID, currencyFrom, currencyTo, amount)
}
