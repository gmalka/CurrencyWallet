package grpc

import (
	"context"
	"errors"

	"github.com/gmalka/currency-wallet/gw-exchanger/internal/errorcustom"
	"github.com/gmalka/currency-wallet/gw-exchanger/internal/exchangepb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type ExchangeHandler struct {
	exchangepb.UnimplementedExchangeServiceServer
	service ExchangeService
}

func (s *ExchangeHandler) GetExchangeRates(ctx context.Context, _ *exchangepb.Empty) (*exchangepb.ExchangeRatesResponse, error) {
	rates, err := s.service.GetExchangeRates(ctx)
	if err != nil {
		return nil, handleError(err)
	}
	return &exchangepb.ExchangeRatesResponse{Rates: rates}, nil
}

func NewExchangeHandler(service ExchangeService) *ExchangeHandler {
	return &ExchangeHandler{
		service: service,
	}
}

func handleError(err error) error {
	if err == nil {
		return nil
	}

	var custom customError
	if errors.As(err, &custom) {
		code := errorcustom.GRPCCode(custom.Code())
		if code != codes.Internal {
			return status.Error(code, custom.Message())
		}
	}

	return status.Error(codes.Internal, "Internal server error")
}
