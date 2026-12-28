package grpc

import (
	"context"
	"time"

	"github.com/gmalka/currency-wallet/gw-exchanger/internal/exchangepb"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func NewServer(handler *ExchangeHandler) *grpc.Server {
	server := grpc.NewServer(grpc.UnaryInterceptor(logRequest))

	exchangepb.RegisterExchangeServiceServer(server, handler)

	return server
}

func logRequest(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
	start := time.Now()
	resp, err := handler(ctx, req)
	code := status.Code(err)
	level := zerolog.ErrorLevel
	switch code {
	case codes.OK:
		level = zerolog.InfoLevel
	case codes.InvalidArgument, codes.NotFound, codes.Canceled:
		level = zerolog.WarnLevel
	}
	log.WithLevel(level).
		Str("method", info.FullMethod).
		Str("code", code.String()).
		Dur("duration_ms", time.Since(start)).
		Msg("gRPC request completed")
	return resp, err
}
