package walletservice

import (
	"context"
	"net/http"
	"testing"
	"testing/synctest"
	"time"
	"uuid"

	"github.com/gmalka/currency-wallet/gw-currency-wallet/internal/errorcustom"
	"github.com/lib/pq"
	"github.com/lib/pq/pqerror"
	"github.com/shopspring/decimal"
	"go.uber.org/mock/gomock"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestWalletService_Deposit_Retry(t *testing.T) {
	id := uuid.New()
	amount := decimal.NewFromInt(1)
	rates := map[string]float64{"USD": 1}
	unavailable := errorcustom.ErrExchangeUnavailable.WithCode(http.StatusServiceUnavailable).
		WithCause(status.Error(codes.Unavailable, "offline"))
	timeout := errorcustom.ErrExchangeTimeout.WithCode(http.StatusGatewayTimeout).
		WithCause(status.Error(codes.DeadlineExceeded, "timeout"))

	tests := []struct {
		name        string
		cancelAfter time.Duration
		setup       func(context.Context, walletMocks)
		wantErr     bool
	}{
		{
			name: "deposit succeeds when rates recover",
			setup: func(ctx context.Context, m walletMocks) {
				m.provider.EXPECT().GetExchangeRates(ctx).Return(nil, unavailable)
				m.provider.EXPECT().GetExchangeRates(ctx).Return(rates, nil)
				m.repo.EXPECT().Deposit(ctx, id, "USD", gomock.Cond(amount.Equal))
				m.publisher.EXPECT().PublishEvent(ctx, gomock.Any())
			},
		},
		{
			name: "deposit succeeds after gRPC timeout",
			setup: func(ctx context.Context, m walletMocks) {
				m.provider.EXPECT().GetExchangeRates(ctx).Return(nil, timeout)
				m.provider.EXPECT().GetExchangeRates(ctx).Return(rates, nil)
				m.repo.EXPECT().Deposit(ctx, id, "USD", gomock.Cond(amount.Equal))
				m.publisher.EXPECT().PublishEvent(ctx, gomock.Any())
			},
		},
		{
			name: "deposit exhausts retries after gRPC timeouts",
			setup: func(ctx context.Context, m walletMocks) {
				m.provider.EXPECT().GetExchangeRates(ctx).Return(nil, timeout).Times(4)
				m.publisher.EXPECT().PublishEvent(ctx, gomock.Any())
			},
			wantErr: true,
		},
		{
			name:        "deposit cancelled while waiting for rates",
			cancelAfter: 100 * time.Millisecond,
			setup: func(ctx context.Context, m walletMocks) {
				m.provider.EXPECT().GetExchangeRates(ctx).Return(nil, unavailable)
				m.publisher.EXPECT().PublishEvent(ctx, gomock.Any())
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				ctrl := gomock.NewController(t)
				m := walletMocks{
					repo:      NewMockWalletRepository(ctrl),
					provider:  NewMockExchangeRateProvider(ctrl),
					publisher: NewMockEventPublisher(ctrl),
				}
				ctx, cancel := context.WithCancel(t.Context())
				defer cancel()
				if tt.cancelAfter > 0 {
					time.AfterFunc(tt.cancelAfter, cancel)
				}
				tt.setup(ctx, m)
				s := NewWalletService(m.repo, m.provider, m.publisher)

				_, err := s.Deposit(ctx, id, "USD", amount)
				if (err != nil) != tt.wantErr {
					t.Errorf("Deposit() error = %v, wantErr %v", err, tt.wantErr)
				}
			})
		})
	}
}

func TestWalletService_Withdraw_Retry(t *testing.T) {
	id := uuid.New()
	amount := decimal.NewFromInt(1)
	deadlock := errorcustom.ErrDatabase.WithCode(http.StatusInternalServerError).
		WithCause(&pq.Error{Code: pqerror.TRDeadlockDetected})

	uniqueViolation := errorcustom.ErrDatabase.WithCode(http.StatusInternalServerError).
		WithCause(&pq.Error{Code: pqerror.UniqueViolation})

	tests := []struct {
		name    string
		setup   func(context.Context, walletMocks)
		wantErr bool
	}{
		{
			name: "withdraw succeeds on last retry",
			setup: func(ctx context.Context, m walletMocks) {
				m.repo.EXPECT().Withdraw(ctx, id, "USD", gomock.Cond(amount.Equal)).Return(nil, deadlock).Times(3)
				m.repo.EXPECT().Withdraw(ctx, id, "USD", gomock.Cond(amount.Equal))
				m.publisher.EXPECT().PublishEvent(ctx, gomock.Any())
			},
		},
		{
			name: "withdraw exhausts retries",
			setup: func(ctx context.Context, m walletMocks) {
				m.repo.EXPECT().Withdraw(ctx, id, "USD", gomock.Cond(amount.Equal)).Return(nil, deadlock).Times(4)
				m.publisher.EXPECT().PublishEvent(ctx, gomock.Any())
			},
			wantErr: true,
		},
		{
			name: "withdraw does not retry PostgreSQL unique violation",
			setup: func(ctx context.Context, m walletMocks) {
				m.repo.EXPECT().Withdraw(ctx, id, "USD", gomock.Cond(amount.Equal)).Return(nil, uniqueViolation)
				m.publisher.EXPECT().PublishEvent(ctx, gomock.Any())
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				ctrl := gomock.NewController(t)
				m := walletMocks{
					repo:      NewMockWalletRepository(ctrl),
					provider:  NewMockExchangeRateProvider(ctrl),
					publisher: NewMockEventPublisher(ctrl),
				}
				ctx := t.Context()
				tt.setup(ctx, m)
				s := NewWalletService(m.repo, m.provider, m.publisher)

				_, err := s.Withdraw(ctx, id, "USD", amount)
				if (err != nil) != tt.wantErr {
					t.Errorf("Withdraw() error = %v, wantErr %v", err, tt.wantErr)
				}
			})
		})
	}
}

func TestWalletService_Exchange_Retry(t *testing.T) {
	id := uuid.New()
	amount := decimal.NewFromInt(1)

	serializationFailure := errorcustom.ErrDatabase.WithCode(http.StatusInternalServerError).
		WithCause(&pq.Error{Code: pqerror.TRSerializationFailure})

	tests := []struct {
		name    string
		setup   func(context.Context, walletMocks)
		wantErr bool
	}{
		{
			name: "exchange recalculates amounts after serialization failure",
			setup: func(ctx context.Context, m walletMocks) {
				m.provider.EXPECT().GetExchangeRates(ctx).Return(map[string]float64{"USD": 1, "RUB": 90}, nil)
				m.repo.EXPECT().Exchange(ctx, id, "USD", "RUB", gomock.Cond(amount.Equal), gomock.Cond(decimal.NewFromInt(90).Equal)).
					Return(nil, serializationFailure)
				m.provider.EXPECT().GetExchangeRates(ctx).Return(map[string]float64{"USD": 1, "RUB": 95}, nil)
				m.repo.EXPECT().Exchange(ctx, id, "USD", "RUB", gomock.Cond(amount.Equal), gomock.Cond(decimal.NewFromInt(95).Equal))
				m.publisher.EXPECT().PublishEvent(ctx, gomock.Any())
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				ctrl := gomock.NewController(t)
				m := walletMocks{
					repo:      NewMockWalletRepository(ctrl),
					provider:  NewMockExchangeRateProvider(ctrl),
					publisher: NewMockEventPublisher(ctrl),
				}
				ctx := t.Context()
				tt.setup(ctx, m)
				s := NewWalletService(m.repo, m.provider, m.publisher)

				_, _, err := s.Exchange(ctx, id, "USD", "RUB", amount)
				if (err != nil) != tt.wantErr {
					t.Errorf("Exchange() error = %v, wantErr %v", err, tt.wantErr)
				}
			})
		})
	}
}
