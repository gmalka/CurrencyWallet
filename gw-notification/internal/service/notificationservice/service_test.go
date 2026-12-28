package notificationservice

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"github.com/gmalka/currency-wallet/gw-notification/models"
	"go.uber.org/mock/gomock"
)

func TestNotificationService_SaveOperations(t *testing.T) {
	deposit := models.WalletEvent{Status: models.EventStatusSuccess, TransactionID: "a", Type: models.EventTypeDeposit, Currency: "RUB", Amount: 30000}
	withdraw := models.WalletEvent{Status: models.EventStatusSuccess, TransactionID: "b", Type: models.EventTypeWithdraw, Currency: "USD", Amount: 30000.01}
	exchange := models.WalletEvent{Status: models.EventStatusSuccess, TransactionID: "c", Type: models.EventTypeExchange, Currency: "USD", Amount: 1000, ToCurrency: "RUB", ToAmount: 90000}
	tests := []struct {
		name      string
		minAmount float64
		events    []models.WalletEvent
		setup     func(context.Context, *MockOperationRepository)
	}{
		{
			name:      "empty batch",
			minAmount: 30000,
		},
		{
			name:      "skip repository when all operations are filtered out",
			minAmount: 30000,
			events: []models.WalletEvent{
				exchange,
				{TransactionID: "failed", Status: models.EventStatusFailed, Amount: 50000},
				{TransactionID: " ", Status: models.EventStatusSuccess, Amount: 50000},
			},
		},
		{
			name:      "skip failed operation above threshold",
			minAmount: 30000,
			events:    []models.WalletEvent{{TransactionID: "failed", Status: models.EventStatusFailed, Amount: 50000}, deposit},
			setup: func(ctx context.Context, repo *MockOperationRepository) {
				repo.EXPECT().SaveOperations(ctx, []models.WalletEvent{deposit}).Return(nil)
			},
		},
		{
			name:      "below threshold",
			minAmount: 30000,
			events:    []models.WalletEvent{{Status: models.EventStatusSuccess, TransactionID: "d", Amount: 29999.99}},
		},
		{
			name:      "exchange uses source amount",
			minAmount: 30000,
			events:    []models.WalletEvent{exchange},
		},
		{
			name:      "custom threshold",
			minAmount: 1000,
			events:    []models.WalletEvent{exchange},
			setup: func(ctx context.Context, repo *MockOperationRepository) {
				repo.EXPECT().SaveOperations(ctx, []models.WalletEvent{exchange}).Return(nil)
			},
		},
		{
			name:      "skip missing IDs and keep amounts at or above threshold",
			minAmount: 30000,
			events: []models.WalletEvent{
				deposit,
				{Status: models.EventStatusSuccess, Amount: 40000},
				exchange,
				{Status: models.EventStatusSuccess, TransactionID: " ", Amount: 50000},
				withdraw,
			},
			setup: func(ctx context.Context, repo *MockOperationRepository) {
				repo.EXPECT().SaveOperations(ctx, []models.WalletEvent{deposit, withdraw}).Return(nil)
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := NewMockOperationRepository(gomock.NewController(t))
			ctx := t.Context()
			if tt.setup != nil {
				tt.setup(ctx, repo)
			}
			s := NewNotificationService(repo, tt.minAmount)

			if err := s.SaveOperations(ctx, tt.events); err != nil {
				t.Errorf("SaveOperations() error = %v", err)
			}
		})
	}
}

func TestNotificationService_SaveOperations_Retry(t *testing.T) {
	events := []models.WalletEvent{{Status: models.EventStatusSuccess, TransactionID: "a", Amount: 30000}}
	offline := errors.New("MongoDB unavailable")

	tests := []struct {
		name        string
		setup       func(context.Context, *MockOperationRepository)
		cancelAfter time.Duration
		wantElapsed time.Duration
		wantErr     bool
	}{
		{
			name: "success on first retry",
			setup: func(ctx context.Context, repo *MockOperationRepository) {
				repo.EXPECT().SaveOperations(ctx, events).Return(offline)
				repo.EXPECT().SaveOperations(ctx, events).Return(nil)
			},
			wantElapsed: time.Second,
		},
		{
			name: "success on last retry",
			setup: func(ctx context.Context, repo *MockOperationRepository) {
				repo.EXPECT().SaveOperations(ctx, events).Return(offline).Times(3)
				repo.EXPECT().SaveOperations(ctx, events).Return(nil)
			},
			wantElapsed: 3 * time.Second,
		},
		{
			name: "retries exhausted",
			setup: func(ctx context.Context, repo *MockOperationRepository) {
				repo.EXPECT().SaveOperations(ctx, events).Return(offline).Times(4)
			},
			wantElapsed: 3 * time.Second,
			wantErr:     true,
		},
		{
			name: "cancel during retry delay",
			setup: func(ctx context.Context, repo *MockOperationRepository) {
				repo.EXPECT().SaveOperations(ctx, events).Return(offline)
			},
			cancelAfter: 100 * time.Millisecond,
			wantElapsed: 100 * time.Millisecond,
			wantErr:     true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				ctx, cancel := context.WithCancel(t.Context())
				defer cancel()
				if tt.cancelAfter > 0 {
					time.AfterFunc(tt.cancelAfter, cancel)
				}
				repo := NewMockOperationRepository(gomock.NewController(t))
				tt.setup(ctx, repo)
				s := NewNotificationService(repo, 30000)

				start := time.Now()
				err := s.SaveOperations(ctx, events)
				if (err != nil) != tt.wantErr {
					t.Errorf("SaveOperations() error = %v, wantErr %v", err, tt.wantErr)
				}
				if got := time.Since(start); got != tt.wantElapsed {
					t.Errorf("SaveOperations() elapsed = %v, want %v", got, tt.wantElapsed)
				}
			})
		})
	}
}
