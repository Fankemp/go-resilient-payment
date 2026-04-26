package main

import (
	"math/rand"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func main() {
	rand.Seed(time.Now().UnixNano())
	r := gin.Default()

	r.POST("/pay", func(c *gin.Context) {
		time.Sleep(2 * time.Second)

		if rand.Intn(100) < 70 {
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": "bank_system_overloaded"})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"status": "success",
			"tx_id":  "bank_transaction_555",
		})
	})

	r.Run(":9090")
}
