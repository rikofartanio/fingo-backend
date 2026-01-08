package dto

import "time"

type SecureUserResponse struct {
	ID          uint   `json:"id"`
	Name        string `json:"name"`
	PhoneMasked string `json:"phone"`
}

type TransactionResponse struct {
	ID           uint    `json:"id"`
	Type         string  `json:"type"`
	Amount       float64 `json:"amount"`
	BalanceAfter float64 `json:"balance_after"`
	CreatedAt    string  `json:"created_at"`
}

type AccountResponse struct {
	ID        uint      `json:"id"`
	UserID    uint      `json:"user_id"`
	AccountNo string    `json:"account_no"`
	Balance   float64   `json:"balance"`
	Type      string    `json:"type"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
