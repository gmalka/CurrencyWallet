package exchangeservice

import "context"

type ExchangeService struct {
	exchangeRepository ExchangeRepository
}

func (e *ExchangeService) GetExchangeRates(ctx context.Context) (map[string]float64, error) {
	rates, err := e.exchangeRepository.GetExchangeRates(ctx)
	if err != nil {
		return nil, err
	}
	result := make(map[string]float64, len(rates))
	for _, rate := range rates {
		result[rate.Currency] = rate.Rate
	}
	return result, nil
}

func NewExchangeService(exchangeRepository ExchangeRepository) Service {
	service := &ExchangeService{exchangeRepository: exchangeRepository}
	return &LoggingMiddleware{next: service}
}
