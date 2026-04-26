package domain

import "time"

type Order struct {
	ID           int64     `db:"id" json:"id"`
	CustomerName string    `db:"customer_name" json:"customer_name"`
	Amount       float64   `db:"amount" json:"amount"`
	Status       string    `db:"status" json:"status"`
	CreatedAt    time.Time `db:"created_at" json:"created_at"`
}

type PaymentRequest struct {
	CustomerName string  `json:"customer_name" binding:"required"`
	Amount       float64 `json:"amount" binding:"required"`
}