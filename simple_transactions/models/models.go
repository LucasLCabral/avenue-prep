package models

import "fmt"

type TransactionType string

const (
	Credit TransactionType = "deposit"
	Debit  TransactionType = "withdraw"
)

type Transaction struct {
	UserID string          `json:"user_id"`
	Amount Money           `json:"amount"`
	Type   TransactionType `json:"type"`
}

type Money int64

func NewMoney(amount float64) Money {
	return Money(amount * 100)
}
func (m Money) ToFloat() float64 {
	return float64(m) / 100
}
func (m Money) String() string {
	return fmt.Sprintf("%.2f", m.ToFloat())
}
