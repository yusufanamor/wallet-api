package main

import (
	"wallet-api/config"
	"wallet-api/handlers"
	"wallet-api/middleware"
	"wallet-api/services"

	"github.com/gin-gonic/gin"
)

func main() {
	config.ConnectDB()

	r := gin.Default()

	r.POST("/register", handlers.Register)
	r.POST("/login", handlers.Login)

	auth := r.Group("/")
	auth.Use(middleware.AuthMiddleware())
	{
		auth.POST("/topup", handlers.TopUp)
		auth.POST("/pay", handlers.Payment)
		auth.POST("/transfer", handlers.Transfer)
		auth.GET("/transactions", handlers.GetTransactions)
		auth.PUT("/profile", handlers.UpdateProfile)
	}

	go services.StartWorker()

	r.Run(":8080")
}
