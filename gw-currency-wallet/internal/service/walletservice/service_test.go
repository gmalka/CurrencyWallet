package walletservice

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"uuid"

	"github.com/gmalka/currency-wallet/gw-currency-wallet/internal/errorcustom"
	"github.com/gmalka/currency-wallet/gw-currency-wallet/models"
	"github.com/shopspring/decimal"
	"go.uber.org/mock/gomock"
)

type walletMocks struct {
	repo      *MockWalletRepository
	provider  *MockExchangeRateProvider
	publisher *MockEventPublisher
}

func TestWalletService_Deposit(t *testing.T) {
	id := uuid.New()
	amount := decimal.RequireFromString("100.555")
	rounded := decimal.RequireFromString("100.55")
	updated := decimal.RequireFromString("150.55")
	rates := map[string]float64{"USD": 1}

	tests := []struct {
		name        string
		setup       func(context.Context, walletMocks)
		wantBalance map[string]decimal.Decimal
		wantErr     bool
	}{
		{
			name: "deposit rounds down and returns updated balance",
			setup: func(ctx context.Context, m walletMocks) {
				m.provider.EXPECT().GetExchangeRates(ctx).Return(rates, nil)
				m.repo.EXPECT().Deposit(ctx, id, "USD", gomock.Cond(rounded.Equal)).
					Return([]models.Wallet{{Currency: "USD", Balance: updated}}, nil)
				m.publisher.EXPECT().PublishEvent(ctx, gomock.Any())
			},
			wantBalance: map[string]decimal.Decimal{"USD": updated},
		},
		{
			name: "deposit fails before repository call",
			setup: func(ctx context.Context, m walletMocks) {
				m.provider.EXPECT().GetExchangeRates(ctx).Return(nil, errors.New("rates unavailable"))
				m.publisher.EXPECT().PublishEvent(ctx, gomock.Any())
			},
			wantErr: true,
		},
		{
			name: "deposit commit result unknown",
			setup: func(ctx context.Context, m walletMocks) {
				m.provider.EXPECT().GetExchangeRates(ctx).Return(rates, nil)
				m.repo.EXPECT().Deposit(ctx, id, "USD", gomock.Cond(rounded.Equal)).
					Return(nil, errorcustom.ErrDatabase.WithCause(errors.New("connection lost during commit")))
				m.publisher.EXPECT().PublishEvent(ctx, gomock.Any())
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			m := walletMocks{
				repo:      NewMockWalletRepository(ctrl),
				provider:  NewMockExchangeRateProvider(ctrl),
				publisher: NewMockEventPublisher(ctrl),
			}
			ctx := t.Context()
			tt.setup(ctx, m)
			s := NewWalletService(m.repo, m.provider, m.publisher)

			gotBalance, err := s.Deposit(ctx, id, "USD", amount)
			if (err != nil) != tt.wantErr {
				t.Errorf("Deposit() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(gotBalance, tt.wantBalance) {
				t.Errorf("Deposit() balance = %v, want %v", gotBalance, tt.wantBalance)
			}
		})
	}
}

func TestWalletService_Withdraw(t *testing.T) {
	id := uuid.New()
	amount := decimal.RequireFromString("100.555")
	rounded := decimal.RequireFromString("100.56")

	tests := []struct {
		name    string
		setup   func(context.Context, walletMocks)
		wantErr bool
	}{
		{
			name: "withdraw rounds up",
			setup: func(ctx context.Context, m walletMocks) {
				m.repo.EXPECT().Withdraw(ctx, id, "USD", gomock.Cond(rounded.Equal))
				m.publisher.EXPECT().PublishEvent(ctx, gomock.Any())
			},
		},
		{
			name: "publish error after successful withdrawal",
			setup: func(ctx context.Context, m walletMocks) {
				m.repo.EXPECT().Withdraw(ctx, id, "USD", gomock.Cond(rounded.Equal))
				m.publisher.EXPECT().PublishEvent(ctx, gomock.Any()).Return(errors.New("Kafka unavailable"))
			},
		},
		{
			name: "withdraw fails",
			setup: func(ctx context.Context, m walletMocks) {
				m.repo.EXPECT().Withdraw(ctx, id, "USD", gomock.Cond(rounded.Equal)).Return(nil, errorcustom.ErrInsufficientFunds)
				m.publisher.EXPECT().PublishEvent(ctx, gomock.Any())
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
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
	}
}

func TestWalletService_Exchange(t *testing.T) {
	id := uuid.New()
	amount := decimal.RequireFromString("90.899")
	rates := map[string]float64{"USD": 1, "RUB": 90}
	debited := decimal.NewFromInt(90)
	converted := decimal.NewFromInt(1)
	updatedUSD := decimal.NewFromInt(11)
	wallets := []models.Wallet{
		{Currency: "RUB", Balance: decimal.RequireFromString("0.89")},
		{Currency: "USD", Balance: updatedUSD},
	}
	balance := map[string]decimal.Decimal{"RUB": decimal.RequireFromString("0.89"), "USD": updatedUSD}

	tests := []struct {
		name        string
		setup       func(context.Context, walletMocks)
		wantBalance map[string]decimal.Decimal
		wantAmount  decimal.Decimal
		wantErr     bool
	}{
		{
			name: "success",
			setup: func(ctx context.Context, m walletMocks) {
				m.provider.EXPECT().GetExchangeRates(ctx).Return(rates, nil)
				m.repo.EXPECT().Exchange(ctx, id, "RUB", "USD", gomock.Cond(debited.Equal), gomock.Cond(converted.Equal)).
					Return(wallets, nil)
				m.publisher.EXPECT().PublishEvent(ctx, gomock.Any())
			},
			wantBalance: balance,
			wantAmount:  converted,
		},
		{
			name: "repository error",
			setup: func(ctx context.Context, m walletMocks) {
				m.provider.EXPECT().GetExchangeRates(ctx).Return(rates, nil)
				m.repo.EXPECT().Exchange(ctx, id, "RUB", "USD", gomock.Cond(debited.Equal), gomock.Cond(converted.Equal)).
					Return(nil, errors.New("insufficient funds"))
				m.publisher.EXPECT().PublishEvent(ctx, gomock.Any())
			},
			wantErr: true,
		},
		{
			name: "publish error after commit",
			setup: func(ctx context.Context, m walletMocks) {
				m.provider.EXPECT().GetExchangeRates(ctx).Return(rates, nil)
				m.repo.EXPECT().Exchange(ctx, id, "RUB", "USD", gomock.Cond(debited.Equal), gomock.Cond(converted.Equal)).
					Return(wallets, nil)
				m.publisher.EXPECT().PublishEvent(ctx, gomock.Any()).Return(errors.New("offline"))
			},
			wantBalance: balance,
			wantAmount:  converted,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			m := walletMocks{
				repo:      NewMockWalletRepository(ctrl),
				provider:  NewMockExchangeRateProvider(ctrl),
				publisher: NewMockEventPublisher(ctrl),
			}
			ctx := t.Context()
			tt.setup(ctx, m)
			s := NewWalletService(m.repo, m.provider, m.publisher)

			gotBalance, gotAmount, err := s.Exchange(ctx, id, "RUB", "USD", amount)
			if (err != nil) != tt.wantErr {
				t.Errorf("Exchange() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(gotBalance, tt.wantBalance) {
				t.Errorf("Exchange() balance = %v, want %v", gotBalance, tt.wantBalance)
			}
			if !gotAmount.Equal(tt.wantAmount) {
				t.Errorf("Exchange() amount = %v, want %v", gotAmount, tt.wantAmount)
			}
		})
	}
}

func TestWalletService_Exchange_Rates(t *testing.T) {
	type args struct {
		from, to string
		amount   decimal.Decimal
	}
	id := uuid.New()
	rates := map[string]float64{"USD": 1, "EUR": 0.85, "RUB": 90}
	rubles := decimal.NewFromInt(9000)
	euros := decimal.NewFromInt(85)

	tests := []struct {
		name    string
		args    args
		setup   func(context.Context, walletMocks)
		want    decimal.Decimal
		wantErr bool
	}{
		{
			name: "cross rate",
			args: args{"RUB", "EUR", rubles},
			setup: func(ctx context.Context, m walletMocks) {
				m.provider.EXPECT().GetExchangeRates(ctx).Return(rates, nil)
				m.repo.EXPECT().Exchange(ctx, id, "RUB", "EUR", gomock.Cond(rubles.Equal), gomock.Cond(euros.Equal))
				m.publisher.EXPECT().PublishEvent(ctx, gomock.Any())
			},
			want: euros,
		},
		{
			name: "reverse pair",
			args: args{"EUR", "RUB", euros},
			setup: func(ctx context.Context, m walletMocks) {
				m.provider.EXPECT().GetExchangeRates(ctx).Return(rates, nil)
				m.repo.EXPECT().Exchange(ctx, id, "EUR", "RUB", gomock.Cond(euros.Equal), gomock.Cond(rubles.Equal))
				m.publisher.EXPECT().PublishEvent(ctx, gomock.Any())
			},
			want: rubles,
		},
		{
			name: "provider unavailable",
			args: args{"RUB", "EUR", rubles},
			setup: func(ctx context.Context, m walletMocks) {
				m.provider.EXPECT().GetExchangeRates(ctx).Return(nil, errors.New("offline"))
				m.publisher.EXPECT().PublishEvent(ctx, gomock.Any())
			},
			wantErr: true,
		},
		{
			name: "unknown source",
			args: args{"ZZZ", "EUR", rubles},
			setup: func(ctx context.Context, m walletMocks) {
				m.provider.EXPECT().GetExchangeRates(ctx).Return(rates, nil)
				m.publisher.EXPECT().PublishEvent(ctx, gomock.Any())
			},
			wantErr: true,
		},
		{
			name: "unknown target",
			args: args{"RUB", "ZZZ", rubles},
			setup: func(ctx context.Context, m walletMocks) {
				m.provider.EXPECT().GetExchangeRates(ctx).Return(rates, nil)
				m.publisher.EXPECT().PublishEvent(ctx, gomock.Any())
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			m := walletMocks{
				repo:      NewMockWalletRepository(ctrl),
				provider:  NewMockExchangeRateProvider(ctrl),
				publisher: NewMockEventPublisher(ctrl),
			}
			ctx := t.Context()
			tt.setup(ctx, m)
			s := NewWalletService(m.repo, m.provider, m.publisher)

			_, got, err := s.Exchange(ctx, id, tt.args.from, tt.args.to, tt.args.amount)
			if (err != nil) != tt.wantErr {
				t.Errorf("Exchange() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !got.Equal(tt.want) {
				t.Errorf("Exchange() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_calculateExchange(t *testing.T) {
	type args struct {
		amount   decimal.Decimal
		fromRate decimal.Decimal
		toRate   decimal.Decimal
	}
	usd := decimal.NewFromInt(1)
	rub := decimal.NewFromInt(90)
	eur := decimal.RequireFromString("0.85")
	cent := decimal.RequireFromString("0.01")
	requested := decimal.RequireFromString("90.89")
	tests := []struct {
		name     string
		args     args
		wantFrom decimal.Decimal
		wantTo   decimal.Decimal
		wantErr  bool
	}{
		{name: "keep unused rubles", args: args{requested, rub, usd}, wantFrom: decimal.NewFromInt(90), wantTo: usd},
		{name: "round fractional debit up", args: args{requested, decimal.RequireFromString("90.000000000001"), usd}, wantFrom: decimal.RequireFromString("90.01"), wantTo: usd},
		{name: "from base", args: args{decimal.RequireFromString("10.55"), usd, eur}, wantFrom: decimal.RequireFromString("10.55"), wantTo: decimal.RequireFromString("8.96")},
		{name: "to base without intermediate rounding", args: args{decimal.NewFromInt(87), decimal.NewFromInt(87), usd}, wantFrom: decimal.NewFromInt(87), wantTo: usd},
		{name: "cross rate", args: args{decimal.NewFromInt(9000), rub, eur}, wantFrom: decimal.NewFromInt(9000), wantTo: decimal.NewFromInt(85)},
		{name: "fractional rates", args: args{decimal.NewFromInt(9125), decimal.RequireFromString("91.25"), decimal.RequireFromString("0.92")}, wantFrom: decimal.NewFromInt(9125), wantTo: decimal.NewFromInt(92)},
		{name: "just below whole cent", args: args{usd, usd, decimal.RequireFromString("0.849999999999")}, wantFrom: decimal.RequireFromString("0.99"), wantTo: decimal.RequireFromString("0.84")},
		{name: "fractional cent", args: args{usd, eur, usd}, wantFrom: usd, wantTo: decimal.RequireFromString("1.17")},
		{name: "below one cent", args: args{cent, usd, eur}, wantErr: true},
		{name: "zero source rate", args: args{usd, decimal.Zero, eur}, wantErr: true},
		{name: "zero target rate", args: args{usd, rub, decimal.Zero}, wantErr: true},
		{name: "negative rates", args: args{usd, rub.Neg(), eur.Neg()}, wantErr: true},
		{name: "large credit", args: args{decimal.New(1, 16), usd, rub}, wantFrom: decimal.New(1, 16), wantTo: decimal.New(9, 17)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotFrom, gotTo, err := calculateExchange(tt.args.amount, tt.args.fromRate, tt.args.toRate)
			if (err != nil) != tt.wantErr {
				t.Errorf("calculateExchange() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !gotFrom.Equal(tt.wantFrom) || !gotTo.Equal(tt.wantTo) {
				t.Errorf("calculateExchange() = (%v, %v), want (%v, %v)", gotFrom, gotTo, tt.wantFrom, tt.wantTo)
			}
		})
	}
}
