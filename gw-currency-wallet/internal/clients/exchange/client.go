package exchange

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/gmalka/currency-wallet/gw-currency-wallet/internal/errorcustom"
	"github.com/rs/zerolog/log"
)

const ratesCacheKey = "exchange:rates"

type CachedExchangeClient struct {
	exchanger ExchangeRateProvider
	cache     RateCache
}

func NewCachedExchangeClient(exchanger ExchangeRateProvider, cache RateCache) *CachedExchangeClient {
	return &CachedExchangeClient{exchanger: exchanger, cache: cache}
}

func (c *CachedExchangeClient) GetExchangeRates(ctx context.Context) (map[string]float64, error) {
	data, found, err := c.cache.Get(ctx, ratesCacheKey)
	if err != nil {
		log.Warn().Err(err).Msg("Failed to read cached rates")
	} else if found {
		var cached map[string]float64
		if err := json.Unmarshal(data, &cached); err == nil {
			return cached, nil
		}
	}

	rates, err := c.exchanger.GetExchangeRates(ctx)
	if err != nil {
		return nil, err
	}
	data, err = json.Marshal(rates)
	if err != nil {
		return nil, errorcustom.ErrInternalServer.WithCode(http.StatusInternalServerError).WithCause(err)
	}
	if err := c.cache.Add(ctx, ratesCacheKey, data); err != nil {
		log.Warn().Err(err).Msg("Failed to cache rates")
	}
	return rates, nil
}
