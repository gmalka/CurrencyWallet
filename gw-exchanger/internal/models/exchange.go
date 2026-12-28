package models

type Exchange struct {
	Currency string  `json:"currency"`
	Rate     float64 `json:"rate"`
}
