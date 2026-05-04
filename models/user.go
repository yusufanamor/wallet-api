package models

import "time"

type User struct {
	ID          string `gorm:"primaryKey"`
	FirstName   string
	LastName    string
	PhoneNumber string `gorm:"unique"`
	Address     string
	PIN         string
	Balance     int
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
