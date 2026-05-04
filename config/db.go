package config

import (
	"log"
	"wallet-api/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDB() {
	dsn := "host=localhost user=postgres password=postgres dbname=wallet port=5432 sslmode=disable"

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("DB Connection failed")
	}

	DB = db

	db.AutoMigrate(
		&models.User{},
		&models.Transaction{},
		&models.TransferQueue{},
	)
}
