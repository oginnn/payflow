package model

import "time"

type TransactionEvent struct {
	Type       string    `json:"type"`
	FromUserId int       `json:"from_user_id,omitempty"`
	ToUserId   int       `json:"to_user_id"`
	Amount     int64     `json:"amount"`
	Timestamp  time.Time `json:"timestamp"`
}
