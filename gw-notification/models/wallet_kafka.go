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
	TransactionID string    `json:"transaction_id" bson:"_id"`
	UserID        string    `json:"user_id" bson:"user_id"`
	Type          string    `json:"type" bson:"type"`
	Status        string    `json:"status" bson:"status"`
	Amount        float64   `json:"amount" bson:"amount"`
	Currency      string    `json:"currency" bson:"currency"`
	ToAmount      float64   `json:"to_amount,omitempty" bson:"to_amount,omitempty"`
	ToCurrency    string    `json:"to_currency,omitempty" bson:"to_currency,omitempty"`
	CreatedAt     time.Time `json:"created_at" bson:"created_at"`
}
