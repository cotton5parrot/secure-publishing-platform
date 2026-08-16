package middleware

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"net/http"
)

type TransactionIdHeader struct {
	TransactionId string `header:"X-Request-ID"`
}

func ValidateTransactionId() gin.HandlerFunc {
	return func(c *gin.Context) {
		header, err := GetTransactionHeader(c)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "internal server error"})
		}
		if header.TransactionId == "" {
			c.Next()
		} else {
			id := uuid.NewString()
			c.Header("X-Request-ID", id)
			c.Request.Header.Add("X-Request-ID", id)
			c.Next()
		}
	}
}

func GetTransactionHeader(c *gin.Context) (*TransactionIdHeader, error) {
	var header TransactionIdHeader
	if err := c.ShouldBindHeader(&header); err != nil {
		return nil, err
	}
	return &header, nil
}
