package walletservice

import (
	"context"
	"time"

	"github.com/gmalka/currency-wallet/gw-currency-wallet/models"
	"github.com/lib/pq"
	"github.com/lib/pq/pqerror"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const maxRetries = 3

func retry(ctx context.Context, operation func() ([]models.Wallet, error)) ([]models.Wallet, uint32, error) {
	if err := ctx.Err(); err != nil {
		return nil, 0, err
	}

	for retries := uint32(0); ; retries++ {
		wallets, err := operation()
		if err == nil || retries == maxRetries {
			return wallets, retries, err
		}

		pgErr := pq.As(err, pqerror.TRSerializationFailure, pqerror.TRDeadlockDetected)
		grpcCode := status.Code(err)
		if pgErr == nil && grpcCode != codes.Unavailable && grpcCode != codes.DeadlineExceeded {
			return nil, retries, err
		}

		select {
		case <-ctx.Done():
			return nil, retries, ctx.Err()
		case <-time.After(time.Second):
		}
	}
}
