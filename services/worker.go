package services

import (
	"time"
	"wallet-api/config"
	"wallet-api/models"
)

func StartWorker() {
	db := config.DB

	for {
		var jobs []models.TransferQueue
		db.Where("status = ?", "PENDING").Find(&jobs)

		for _, job := range jobs {
			process(job)
		}

		time.Sleep(3 * time.Second)
	}
}

func process(job models.TransferQueue) {
	db := config.DB

	var sender, receiver models.User
	db.First(&sender, "id = ?", job.FromUser)
	db.First(&receiver, "id = ?", job.ToUser)

	if sender.Balance < job.Amount {
		db.Model(&job).Update("status", "FAILED")
		return
	}

	sender.Balance -= job.Amount
	receiver.Balance += job.Amount

	db.Save(&sender)
	db.Save(&receiver)

	db.Model(&job).Update("status", "SUCCESS")
}
