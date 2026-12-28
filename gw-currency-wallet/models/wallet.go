package models

import (
	"time"
	"uuid"

	"github.com/shopspring/decimal"
)

type Wallet struct {
	UserID   uuid.UUID       `json:"user_id" db:"user_id"`
	Currency string          `json:"currency" db:"currency"`
	Balance  decimal.Decimal `json:"balance" db:"balance"`

	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}
