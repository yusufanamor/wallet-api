package models

import "time"

type Transaction struct {
	ID            string `gorm:"primaryKey"`
	UserID        string
	Type          string
	Amount        int
	Remarks       string
	BalanceBefore int
	BalanceAfter  int
	Status        string
	CreatedAt     time.Time
}
