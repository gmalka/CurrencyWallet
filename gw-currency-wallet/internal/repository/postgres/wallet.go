package postgres

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"uuid"

	"github.com/gmalka/currency-wallet/gw-currency-wallet/internal/errorcustom"
	"github.com/gmalka/currency-wallet/gw-currency-wallet/models"
	"github.com/jmoiron/sqlx"
	"github.com/shopspring/decimal"
)

const (
	createWalletQuery        = `INSERT INTO wallet (user_id, currency) VALUES ($1, $2)`
	getBalanceQuery          = "SELECT user_id, currency, balance, created_at, updated_at FROM wallet WHERE user_id = $1"
	depositQuery             = `INSERT INTO wallet (user_id, currency, balance) SELECT id, $2, $3 FROM users WHERE id = $1 ON CONFLICT (user_id, currency) DO UPDATE SET balance = wallet.balance + EXCLUDED.balance, updated_at = now()`
	lockBalanceQuery         = "SELECT balance FROM wallet WHERE user_id = $1 AND currency = $2 FOR UPDATE"
	withdrawQuery            = "UPDATE wallet SET balance = balance - $1, updated_at = now() WHERE user_id = $2 AND currency = $3"
	lockExchangeWalletsQuery = "SELECT currency, balance FROM wallet WHERE user_id = $1 AND currency IN ($2, $3) ORDER BY currency FOR UPDATE"
	exchangeDepositQuery     = `INSERT INTO wallet (user_id, currency, balance) VALUES ($1, $2, $3) ON CONFLICT (user_id, currency) DO UPDATE SET balance = wallet.balance + EXCLUDED.balance, updated_at = now()`
)

type WalletRepository struct {
	db *sqlx.DB
}

func (w *WalletRepository) CreateWallet(ctx context.Context, userID uuid.UUID, currency string) error {
	if _, err := w.db.ExecContext(ctx, createWalletQuery, userID, currency); err != nil {
		return errorcustom.ErrDatabase.WithCode(http.StatusInternalServerError).WithCause(err)
	}
	return nil
}

func (w *WalletRepository) GetBalance(ctx context.Context, userID uuid.UUID) ([]models.Wallet, error) {
	result := make([]models.Wallet, 0)
	err := w.db.SelectContext(ctx, &result, getBalanceQuery, userID)
	if err != nil {
		return nil, errorcustom.ErrDatabase.WithCode(http.StatusInternalServerError).WithCause(err)
	}

	return result, nil
}

func (w *WalletRepository) Deposit(ctx context.Context, userID uuid.UUID, currency string, amount decimal.Decimal) ([]models.Wallet, error) {
	tx, err := w.db.BeginTxx(ctx, nil)
	if err != nil {
		return nil, errorcustom.ErrDatabase.WithCode(http.StatusInternalServerError).WithCause(err)
	}
	defer tx.Rollback()

	result, err := tx.ExecContext(ctx, depositQuery, userID, currency, amount)
	if err != nil {
		return nil, errorcustom.ErrDatabase.WithCode(http.StatusInternalServerError).WithCause(err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return nil, errorcustom.ErrDatabase.WithCode(http.StatusInternalServerError).WithCause(err)
	}
	if rows == 0 {
		return nil, errorcustom.ErrUserNotFound.WithCode(http.StatusNotFound)
	}

	var updated []models.Wallet
	if err := tx.SelectContext(ctx, &updated, getBalanceQuery, userID); err != nil {
		return nil, errorcustom.ErrDatabase.WithCode(http.StatusInternalServerError).WithCause(err)
	}
	if err := tx.Commit(); err != nil {
		return nil, errorcustom.ErrDatabase.WithCode(http.StatusInternalServerError).WithCause(err)
	}
	return updated, nil
}

func (w *WalletRepository) Withdraw(ctx context.Context, userID uuid.UUID, currency string, amount decimal.Decimal) ([]models.Wallet, error) {
	tx, err := w.db.BeginTxx(ctx, nil)
	if err != nil {
		return nil, errorcustom.ErrDatabase.WithCode(http.StatusInternalServerError).WithCause(err)
	}
	defer tx.Rollback()

	var balance decimal.Decimal
	if err := tx.GetContext(ctx, &balance, lockBalanceQuery, userID, currency); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errorcustom.ErrWalletNotFound.WithCode(http.StatusNotFound).WithCause(err)
		}
		return nil, errorcustom.ErrDatabase.WithCode(http.StatusInternalServerError).WithCause(err)
	}
	if balance.LessThan(amount) {
		return nil, errorcustom.ErrInsufficientFunds.WithCode(http.StatusBadRequest)
	}

	if _, err := tx.ExecContext(ctx, withdrawQuery, amount, userID, currency); err != nil {
		return nil, errorcustom.ErrDatabase.WithCode(http.StatusInternalServerError).WithCause(err)
	}

	var updated []models.Wallet
	if err := tx.SelectContext(ctx, &updated, getBalanceQuery, userID); err != nil {
		return nil, errorcustom.ErrDatabase.WithCode(http.StatusInternalServerError).WithCause(err)
	}
	if err := tx.Commit(); err != nil {
		return nil, errorcustom.ErrDatabase.WithCode(http.StatusInternalServerError).WithCause(err)
	}
	return updated, nil
}

func (w *WalletRepository) Exchange(ctx context.Context, userID uuid.UUID, currencyFrom, currencyTo string, amountFrom, amountTo decimal.Decimal) ([]models.Wallet, error) {
	tx, err := w.db.BeginTxx(ctx, nil)
	if err != nil {
		return nil, errorcustom.ErrDatabase.WithCode(http.StatusInternalServerError).WithCause(err)
	}
	defer tx.Rollback()

	var wallets []models.Wallet
	if err := tx.SelectContext(ctx, &wallets, lockExchangeWalletsQuery, userID, currencyFrom, currencyTo); err != nil {
		return nil, errorcustom.ErrDatabase.WithCode(http.StatusInternalServerError).WithCause(err)
	}

	found := false
	for _, wallet := range wallets {
		if wallet.Currency == currencyFrom {
			found = true
			if wallet.Balance.LessThan(amountFrom) {
				return nil, errorcustom.ErrInsufficientFunds.WithCode(http.StatusBadRequest)
			}
			break
		}
	}
	if !found {
		return nil, errorcustom.ErrWalletNotFound.WithCode(http.StatusNotFound)
	}

	if _, err := tx.ExecContext(ctx, withdrawQuery, amountFrom, userID, currencyFrom); err != nil {
		return nil, errorcustom.ErrDatabase.WithCode(http.StatusInternalServerError).WithCause(err)
	}
	if _, err := tx.ExecContext(ctx, exchangeDepositQuery, userID, currencyTo, amountTo); err != nil {
		return nil, errorcustom.ErrDatabase.WithCode(http.StatusInternalServerError).WithCause(err)
	}

	var updated []models.Wallet
	if err := tx.SelectContext(ctx, &updated, getBalanceQuery, userID); err != nil {
		return nil, errorcustom.ErrDatabase.WithCode(http.StatusInternalServerError).WithCause(err)
	}
	if err := tx.Commit(); err != nil {
		return nil, errorcustom.ErrDatabase.WithCode(http.StatusInternalServerError).WithCause(err)
	}
	return updated, nil
}

func NewWalletRepository(db *sqlx.DB) *WalletRepository {
	return &WalletRepository{
		db: db,
	}
}
