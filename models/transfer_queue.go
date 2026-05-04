package models

import "time"

type TransferQueue struct {
	ID        string `gorm:"primaryKey"`
	FromUser  string
	ToUser    string
	Amount    int
	Remarks   string
	Status    string
	CreatedAt time.Time
}
