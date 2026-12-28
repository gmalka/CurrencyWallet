package exchange

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"go.uber.org/mock/gomock"
)

func TestCachedExchangeClient_GetExchangeRates(t *testing.T) {
	const key = "exchange:rates"
	rates := map[string]float64{"USD": 1, "EUR": 0.85}
	data := []byte(`{"EUR":0.85,"USD":1}`)
	offline := errors.New("offline")

	tests := []struct {
		name    string
		setup   func(context.Context, *MockExchangeRateProvider, *MockRateCache)
		want    map[string]float64
		wantErr bool
	}{
		{
			name: "load from provider",
			setup: func(ctx context.Context, provider *MockExchangeRateProvider, cache *MockRateCache) {
				cache.EXPECT().Get(ctx, key).Return(nil, false, nil)
				provider.EXPECT().GetExchangeRates(ctx).Return(rates, nil)
				cache.EXPECT().Add(ctx, key, data).Return(nil)
			},
			want: rates,
		},
		{
			name: "use cached rates",
			setup: func(ctx context.Context, provider *MockExchangeRateProvider, cache *MockRateCache) {
				cache.EXPECT().Get(ctx, key).Return([]byte(`{"USD":1,"RUB":91.25}`), true, nil)
			},
			want: map[string]float64{"USD": 1, "RUB": 91.25},
		},
		{
			name: "replace old cache format",
			setup: func(ctx context.Context, provider *MockExchangeRateProvider, cache *MockRateCache) {
				cache.EXPECT().Get(ctx, key).Return([]byte(`[{"currency":"USD","rate":1}]`), true, nil)
				provider.EXPECT().GetExchangeRates(ctx).Return(rates, nil)
				cache.EXPECT().Add(ctx, key, data).Return(nil)
			},
			want: rates,
		},
		{
			name: "cache unavailable",
			setup: func(ctx context.Context, provider *MockExchangeRateProvider, cache *MockRateCache) {
				cache.EXPECT().Get(ctx, key).Return(nil, false, offline)
				provider.EXPECT().GetExchangeRates(ctx).Return(map[string]float64{"USD": 1}, nil)
				cache.EXPECT().Add(ctx, key, []byte(`{"USD":1}`)).Return(offline)
			},
			want: map[string]float64{"USD": 1},
		},
		{
			name: "malformed cache",
			setup: func(ctx context.Context, provider *MockExchangeRateProvider, cache *MockRateCache) {
				cache.EXPECT().Get(ctx, key).Return([]byte("{"), true, nil)
				provider.EXPECT().GetExchangeRates(ctx).Return(rates, nil)
				cache.EXPECT().Add(ctx, key, data).Return(nil)
			},
			want: rates,
		},
		{
			name: "provider unavailable",
			setup: func(ctx context.Context, provider *MockExchangeRateProvider, cache *MockRateCache) {
				cache.EXPECT().Get(ctx, key).Return(nil, false, nil)
				provider.EXPECT().GetExchangeRates(ctx).Return(nil, offline)
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			provider := NewMockExchangeRateProvider(ctrl)
			cache := NewMockRateCache(ctrl)
			ctx := t.Context()
			tt.setup(ctx, provider, cache)
			c := NewCachedExchangeClient(provider, cache)

			got, err := c.GetExchangeRates(ctx)
			if (err != nil) != tt.wantErr {
				t.Errorf("CachedExchangeClient.GetExchangeRates() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("CachedExchangeClient.GetExchangeRates() = %v, want %v", got, tt.want)
			}
		})
	}
}
