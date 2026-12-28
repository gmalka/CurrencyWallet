package postgres

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"time"
	"uuid"

	"github.com/gmalka/currency-wallet/gw-currency-wallet/internal/errorcustom"
	"github.com/jmoiron/sqlx"
)

const (
	createSessionQuery = "INSERT INTO sessions (user_id, refresh_token_hash, expires_at) VALUES ($1, $2, $3)"
	rotateSessionQuery = `UPDATE sessions SET refresh_token_hash = $2 WHERE refresh_token_hash = $1 AND expires_at > now() RETURNING user_id`
	deleteExpiredSessionsQuery = `DELETE FROM sessions WHERE id IN (SELECT id FROM sessions WHERE expires_at <= now() LIMIT $1)`
)

type SessionRepository struct {
	db *sqlx.DB
}

func NewSessionRepository(db *sqlx.DB) *SessionRepository {
	return &SessionRepository{db: db}
}

func (r *SessionRepository) CreateSession(ctx context.Context, userID uuid.UUID, tokenHash []byte, expiresAt time.Time) error {
	if _, err := r.db.ExecContext(ctx, createSessionQuery, userID, tokenHash, expiresAt); err != nil {
		return errorcustom.ErrDatabase.WithCode(http.StatusInternalServerError).WithCause(err)
	}
	return nil
}

func (r *SessionRepository) RotateSession(ctx context.Context, oldHash, newHash []byte) (uuid.UUID, error) {
	var userID uuid.UUID
	err := r.db.GetContext(ctx, &userID, rotateSessionQuery, oldHash, newHash)
	if errors.Is(err, sql.ErrNoRows) {
		return uuid.Nil(), errorcustom.ErrUnauthorized.WithCode(http.StatusUnauthorized).WithCause(err)
	}
	if err != nil {
		return uuid.Nil(), errorcustom.ErrDatabase.WithCode(http.StatusInternalServerError).WithCause(err)
	}
	return userID, nil
}

func (r *SessionRepository) DeleteExpiredSessions(ctx context.Context, limit int) (int64, error) {
	result, err := r.db.ExecContext(ctx, deleteExpiredSessionsQuery, limit)
	if err != nil {
		return 0, errorcustom.ErrDatabase.WithCode(http.StatusInternalServerError).WithCause(err)
	}

	deleted, err := result.RowsAffected()
	if err != nil {
		return 0, errorcustom.ErrDatabase.WithCode(http.StatusInternalServerError).WithCause(err)
	}
	return deleted, nil
}
