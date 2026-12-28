package grpc

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/gmalka/currency-wallet/gw-currency-wallet/config"
	"github.com/gmalka/currency-wallet/gw-currency-wallet/internal/errorcustom"
	"github.com/gmalka/currency-wallet/gw-currency-wallet/internal/exchangepb"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
)

const requestTimeout = 2 * time.Second

var exchangeErrors = map[codes.Code]errorcustom.CustomError{
	codes.Unavailable:      errorcustom.ErrExchangeUnavailable.WithCode(http.StatusServiceUnavailable),
	codes.DeadlineExceeded: errorcustom.ErrExchangeTimeout.WithCode(http.StatusGatewayTimeout),
}

type ExchangeClient struct {
	conn   *grpc.ClientConn
	client exchangepb.ExchangeServiceClient
}

func NewExchangeClient(cfg config.GRPCConfig) (*ExchangeClient, error) {
	conn, err := grpc.NewClient(
		cfg.Address,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return nil, fmt.Errorf("create exchange client: %w", err)
	}

	return &ExchangeClient{
		conn:   conn,
		client: exchangepb.NewExchangeServiceClient(conn),
	}, nil
}

func (c *ExchangeClient) GetExchangeRates(ctx context.Context) (map[string]float64, error) {
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()

	response, err := c.client.GetExchangeRates(ctx, &exchangepb.Empty{})
	if err != nil {
		if custom, ok := exchangeErrors[status.Code(err)]; ok {
			return nil, custom.WithCause(err)
		}
		return nil, errorcustom.ErrInternalServer.WithCode(http.StatusInternalServerError).WithCause(err)
	}

	return response.GetRates(), nil
}

func (c *ExchangeClient) Close() error {
	return c.conn.Close()
}
