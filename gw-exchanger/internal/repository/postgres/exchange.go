package postgres

import (
	"context"
	"net/http"

	"github.com/gmalka/currency-wallet/gw-exchanger/internal/errorcustom"
	"github.com/gmalka/currency-wallet/gw-exchanger/internal/models"
	"github.com/jmoiron/sqlx"
)

const getExchangeRatesQuery = "SELECT currency, rate FROM exchange_rates"

type WalletRepository struct {
	db *sqlx.DB
}

func (w *WalletRepository) GetExchangeRates(ctx context.Context) ([]models.Exchange, error) {
	var result []models.Exchange

	err := w.db.SelectContext(ctx, &result, getExchangeRatesQuery)
	if err != nil {
		return result, errorcustom.ErrDatabase.WithCause(err).WithCode(http.StatusInternalServerError)
	}

	return result, nil
}

func NewWalletRepository(db *sqlx.DB) *WalletRepository {
	return &WalletRepository{
		db: db,
	}
}
