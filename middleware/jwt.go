package middleware

import (
	"strings"
	"wallet-api/utils"

	"github.com/gin-gonic/gin"
)

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.GetHeader("Authorization")

		if token == "" {
			c.JSON(401, gin.H{"message": "Unauthenticated"})
			c.Abort()
			return
		}

		token = strings.Replace(token, "Bearer ", "", 1)

		userID, err := utils.ValidateToken(token)
		if err != nil {
			c.JSON(401, gin.H{"message": "Unauthenticated"})
			c.Abort()
			return
		}

		c.Set("user_id", userID)
		c.Next()
	}
}
