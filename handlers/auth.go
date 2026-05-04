package handlers

import (
	"wallet-api/config"
	"wallet-api/models"
	"wallet-api/utils"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func Register(c *gin.Context) {
	var req models.User
	c.BindJSON(&req)

	db := config.DB

	var existing models.User
	if db.Where("phone_number = ?", req.PhoneNumber).First(&existing).RowsAffected > 0 {
		c.JSON(400, gin.H{"message": "Phone Number already registered"})
		return
	}

	req.ID = uuid.New().String()
	req.PIN = utils.HashPIN(req.PIN)

	db.Create(&req)

	c.JSON(200, gin.H{"status": "SUCCESS", "result": req})
}

func Login(c *gin.Context) {
	var req models.User
	c.BindJSON(&req)

	db := config.DB

	var user models.User
	db.Where("phone_number = ?", req.PhoneNumber).First(&user)

	if user.ID == "" || !utils.CheckPIN(req.PIN, user.PIN) {
		c.JSON(401, gin.H{"message": "Phone Number and PIN doesn’t match."})
		return
	}

	token, _ := utils.GenerateToken(user.ID)

	c.JSON(200, gin.H{"status": "SUCCESS", "result": gin.H{
		"access_token": token,
	}})
}
