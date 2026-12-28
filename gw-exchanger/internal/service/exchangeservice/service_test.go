package exchangeservice

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/gmalka/currency-wallet/gw-exchanger/internal/models"
	"go.uber.org/mock/gomock"
)

func TestExchangeService_GetExchangeRates(t *testing.T) {
	tests := []struct {
		name    string
		setup   func(context.Context, *MockExchangeRepository)
		want    map[string]float64
		wantErr bool
	}{
		{
			name: "all rates",
			setup: func(ctx context.Context, repo *MockExchangeRepository) {
				repo.EXPECT().GetExchangeRates(ctx).Return([]models.Exchange{
					{Currency: "USD", Rate: 1},
					{Currency: "EUR", Rate: 0.85},
					{Currency: "RUB", Rate: 90},
				}, nil)
			},
			want: map[string]float64{"USD": 1, "EUR": 0.85, "RUB": 90},
		},
		{
			name: "empty",
			setup: func(ctx context.Context, repo *MockExchangeRepository) {
				repo.EXPECT().GetExchangeRates(ctx).Return(nil, nil)
			},
			want: map[string]float64{},
		},
		{
			name: "repository error",
			setup: func(ctx context.Context, repo *MockExchangeRepository) {
				repo.EXPECT().GetExchangeRates(ctx).Return(nil, errors.New("offline"))
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := NewMockExchangeRepository(gomock.NewController(t))
			ctx := t.Context()
			tt.setup(ctx, repo)
			s := NewExchangeService(repo)

			got, err := s.GetExchangeRates(ctx)
			if (err != nil) != tt.wantErr {
				t.Errorf("ExchangeService.GetExchangeRates() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ExchangeService.GetExchangeRates() = %v, want %v", got, tt.want)
			}
		})
	}
}
