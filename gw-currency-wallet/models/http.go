package models

import "github.com/shopspring/decimal"

type RegisterRequest struct {
	Username string `json:"username" example:"alice"`
	Email    string `json:"email" example:"alice@example.com"`
	Password string `json:"password" example:"example-password" format:"password"` // От 1 до 72 байт.
}

type LoginRequest struct {
	Username string `json:"username" example:"alice"`
	Password string `json:"password" example:"example-password" format:"password"` // От 1 до 72 байт.
}

type RefreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

type TokenPair struct {
	AccessToken  string `json:"token"`
	RefreshToken string `json:"refresh_token"`
}

type WalletRequest struct {
	Currency string          `json:"currency" example:"USD"`
	Amount   decimal.Decimal `json:"amount" swaggertype:"number" example:"100.555"`
}

type ExchangeRequest struct {
	FromCurrency string          `json:"from_currency" example:"RUB"`
	ToCurrency   string          `json:"to_currency" example:"EUR"`
	Amount       decimal.Decimal `json:"amount" swaggertype:"number" example:"9000"`
}

type MessageResponse struct {
	Message string `json:"message"`
}

type BalanceResponse struct {
	Balance map[string]decimal.Decimal `json:"balance" swaggertype:"object,number" example:"USD:150,RUB:9000,EUR:0"`
}

type WalletResponse struct {
	Message         string                     `json:"message"`
	NewBalance      map[string]decimal.Decimal `json:"new_balance" swaggertype:"object,number" example:"USD:150,RUB:9000,EUR:0"`
	ExchangedAmount *decimal.Decimal           `json:"exchanged_amount,omitempty" swaggertype:"number" example:"85"` // Сумма зачисления только при обмене.
}

type RatesResponse struct {
	Rates map[string]float64 `json:"rates" example:"USD:1,RUB:90,EUR:0.85"`
}
