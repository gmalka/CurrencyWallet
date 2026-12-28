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
	"github.com/lib/pq"
	"github.com/lib/pq/pqerror"
)

const (
	getLoginCredentialsQuery = "SELECT id, password_hash FROM users WHERE username = $1"
	createUserQuery          = "INSERT INTO users (username, email, password_hash) VALUES ($1, $2, $3) RETURNING id"
)

type UserRepository struct {
	db *sqlx.DB
}

func (r *UserRepository) GetLoginCredentials(ctx context.Context, username string) (uuid.UUID, string, error) {
	var user models.User
	err := r.db.GetContext(ctx, &user, getLoginCredentialsQuery, username)
	if errors.Is(err, sql.ErrNoRows) {
		return uuid.Nil(), "", errorcustom.ErrUserNotFound.WithCode(http.StatusNotFound).WithCause(err)
	}
	if err != nil {
		return uuid.Nil(), "", errorcustom.ErrDatabase.WithCode(http.StatusInternalServerError).WithCause(err)
	}
	return user.ID, user.PasswordHash, nil
}

func (r *UserRepository) CreateUser(ctx context.Context, user models.User) (uuid.UUID, error) {
	var userID uuid.UUID
	err := r.db.GetContext(ctx, &userID, createUserQuery, user.Username, user.Email, user.PasswordHash)
	if err != nil {
		if pgErr := pq.As(err, pqerror.UniqueViolation); pgErr != nil {
			switch pgErr.Constraint {
			case "users_username_key", "users_email_key":
				return uuid.Nil(), errorcustom.ErrUserAlreadyExists.WithCode(http.StatusBadRequest).WithCause(err)
			}
		}
		return uuid.Nil(), errorcustom.ErrDatabase.WithCode(http.StatusInternalServerError).WithCause(err)
	}

	return userID, nil
}

func NewUserRepository(db *sqlx.DB) *UserRepository {
	return &UserRepository{db: db}
}
