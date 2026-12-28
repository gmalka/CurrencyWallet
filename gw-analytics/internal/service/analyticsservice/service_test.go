package analyticsservice

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"github.com/gmalka/currency-wallet/gw-analytics/models"
	"go.uber.org/mock/gomock"
)

func TestAnalyticsService_SaveEvents(t *testing.T) {
	deposit := models.AnalyticsEvent{WalletEvent: models.WalletEvent{TransactionID: "a", Type: models.EventTypeDeposit, Status: models.EventStatusSuccess, Amount: 10}}
	failed := models.AnalyticsEvent{WalletEvent: models.WalletEvent{TransactionID: "b", Type: models.EventTypeWithdraw, Status: models.EventStatusFailed, Amount: 50000}}
	tests := []struct {
		name   string
		events []models.AnalyticsEvent
		setup  func(context.Context, *MockEventRepository)
	}{
		{
			name: "empty batch",
		},
		{
			name: "skip repository when all transaction IDs are blank",
			events: []models.AnalyticsEvent{
				{},
				{WalletEvent: models.WalletEvent{TransactionID: " "}},
			},
		},
		{
			name:   "include small and failed operations",
			events: []models.AnalyticsEvent{deposit, {}, failed},
			setup: func(ctx context.Context, repo *MockEventRepository) {
				repo.EXPECT().SaveEvents(ctx, []models.AnalyticsEvent{deposit, failed}).Return(nil)
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := NewMockEventRepository(gomock.NewController(t))
			ctx := t.Context()
			if tt.setup != nil {
				tt.setup(ctx, repo)
			}
			s := NewAnalyticsService(repo)

			if err := s.SaveEvents(ctx, tt.events); err != nil {
				t.Errorf("SaveEvents() error = %v", err)
			}
		})
	}
}

func TestAnalyticsService_SaveEvents_Retry(t *testing.T) {
	events := []models.AnalyticsEvent{
		{WalletEvent: models.WalletEvent{TransactionID: "a", RetryCount: 2}, ReceivedAt: time.Unix(100, 0)},
		{WalletEvent: models.WalletEvent{TransactionID: "b"}, ReceivedAt: time.Unix(100, 0)},
	}
	offline := errors.New("ClickHouse unavailable")

	tests := []struct {
		name        string
		setup       func(context.Context, *MockEventRepository)
		cancelAfter time.Duration
		wantElapsed time.Duration
		wantErr     bool
	}{
		{
			name: "success on first retry",
			setup: func(ctx context.Context, repo *MockEventRepository) {
				repo.EXPECT().SaveEvents(ctx, events).Return(offline)
				repo.EXPECT().SaveEvents(ctx, events).Return(nil)
			},
			wantElapsed: time.Second,
		},
		{
			name: "success on last retry",
			setup: func(ctx context.Context, repo *MockEventRepository) {
				repo.EXPECT().SaveEvents(ctx, events).Return(offline).Times(3)
				repo.EXPECT().SaveEvents(ctx, events).Return(nil)
			},
			wantElapsed: 3 * time.Second,
		},
		{
			name: "retries exhausted",
			setup: func(ctx context.Context, repo *MockEventRepository) {
				repo.EXPECT().SaveEvents(ctx, events).Return(offline).Times(4)
			},
			wantElapsed: 3 * time.Second,
			wantErr:     true,
		},
		{
			name: "cancel during retry delay",
			setup: func(ctx context.Context, repo *MockEventRepository) {
				repo.EXPECT().SaveEvents(ctx, events).Return(offline)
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
				repo := NewMockEventRepository(gomock.NewController(t))
				tt.setup(ctx, repo)
				s := NewAnalyticsService(repo)

				start := time.Now()
				err := s.SaveEvents(ctx, events)
				if (err != nil) != tt.wantErr {
					t.Errorf("SaveEvents() error = %v, wantErr %v", err, tt.wantErr)
				}
				if got := time.Since(start); got != tt.wantElapsed {
					t.Errorf("SaveEvents() elapsed = %v, want %v", got, tt.wantElapsed)
				}
			})
		})
	}
}
