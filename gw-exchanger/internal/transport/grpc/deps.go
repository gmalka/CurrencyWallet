package grpc

import "context"

type ExchangeService interface {
	GetExchangeRates(ctx context.Context) (map[string]float64, error)
}

type customError interface {
	Error() string
	Message() string
	Code() int
}
