package models

import "time"

const (
	EventTypeDeposit  = "deposit"
	EventTypeWithdraw = "withdraw"
	EventTypeExchange = "exchange"

	EventStatusSuccess = "success"
	EventStatusFailed  = "failed"
)

type WalletEvent struct {
	TransactionID string    `json:"transaction_id"`
	UserID        string    `json:"user_id"`
	Type          string    `json:"type"`
	Status        string    `json:"status"`
	Amount        float64   `json:"amount"`
	Currency      string    `json:"currency"`
	ToAmount      float64   `json:"to_amount,omitempty"`
	ToCurrency    string    `json:"to_currency,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
	RetryCount    uint32    `json:"retry_count"`
}
