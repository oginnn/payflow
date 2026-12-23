package model

import "time"

type Wallet struct {
	ID        int       `json:"id"`
	UserID    int       `json:"user_id"`
	Balance   int64     `json:"balance"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Transaction struct {
	ID         int       `json:"id"`
	Type       string    `json:"type"`
	FromUserId *int      `json:"from_user_id,omitempty"`
	ToUserId   int       `json:"to_user_id"`
	Amount     int64     `json:"amount"`
	CreatedAt  time.Time `json:"created_at"`
}

type TopUpRequest struct {
	Amount int64 `json:"amount" binding:"required,gt=0"`
}

type TransferRequest struct {
	ToUserId int   `json:"to_user_id" binding:"required"`
	Amount   int64 `json:"amount" binding:"required,gt=0"`
}

type TransactionEvent struct {
	Type       string    `json:"type"`
	FromUserId int       `json:"from_user_id,omitempty"`
	ToUserId   int       `json:"to_user_id"`
	Amount     int64     `json:"amount"`
	Timestamp  time.Time `json:"timestamp"`
}
