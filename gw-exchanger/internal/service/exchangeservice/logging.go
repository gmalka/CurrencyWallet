package exchangeservice

import (
	"context"
	"time"

	"github.com/rs/zerolog/log"
)

type LoggingMiddleware struct {
	next Service
}

func (m *LoggingMiddleware) GetExchangeRates(ctx context.Context) (rates map[string]float64, err error) {
	start := time.Now()
	defer func() {
		logger := log.Logger.With().
			Str("service", "ExchangeService").
			Str("method", "exchange.getExchangeRates").
			Interface("request", nil).
			Str("took", time.Since(start).String()).
			Logger()
		if err != nil {
			logger.Error().Err(err).Interface("response", nil).Msg("call exchange.getExchangeRates")
			return
		}
		logger.Info().Interface("response", map[string]any{"rates": rates}).Msg("call exchange.getExchangeRates")
	}()
	return m.next.GetExchangeRates(ctx)
}
