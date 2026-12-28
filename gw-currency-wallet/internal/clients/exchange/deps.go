package exchange

import "context"

//go:generate go tool mockgen -source=deps.go -destination=mocks_test.go -package=exchange -typed

type ExchangeRateProvider interface {
	GetExchangeRates(ctx context.Context) (map[string]float64, error)
}

type RateCache interface {
	Get(ctx context.Context, key string) ([]byte, bool, error)
	Add(ctx context.Context, key string, value []byte) error
}
