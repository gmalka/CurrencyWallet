package models

import (
	"time"
	"uuid"

	"github.com/shopspring/decimal"
)

const (
	EventTypeDeposit  = "deposit"
	EventTypeWithdraw = "withdraw"
	EventTypeExchange = "exchange"

	EventStatusSuccess = "success"
	EventStatusFailed  = "failed"
)

type WalletEvent struct {
	TransactionID uuid.UUID       `json:"transaction_id"`
	UserID        uuid.UUID       `json:"user_id"`
	Type          string          `json:"type"`
	Status        string          `json:"status"`
	Amount        decimal.Decimal `json:"amount"`
	Currency      string          `json:"currency"`
	ToAmount      decimal.Decimal `json:"to_amount,omitzero"`
	ToCurrency    string          `json:"to_currency,omitempty"`
	CreatedAt     time.Time       `json:"created_at"`
	RetryCount    uint32          `json:"retry_count"`
}
