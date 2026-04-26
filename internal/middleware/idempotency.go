package middleware

import (
	"net/http"
	"time"

	"github.com/Fankemp/go-resilient-payment/internal/database"
	"github.com/gin-gonic/gin"
)

func Idempotency(rdb *database.RedisClient) gin.HandlerFunc {
	return func(c *gin.Context) {
		key := c.GetHeader("Idempotency-Key")
		if key == "" {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "Idempotency-Key header is required"})
			return
		}

		val, err := rdb.Get(c.Request.Context(), key)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "cache error"})
			return
		}

		if val == "processing" {
			c.AbortWithStatusJSON(http.StatusConflict, gin.H{"error": "request is already in progress"})
			return
		}

		if val != "" {
			c.Data(http.StatusOK, "application/json", []byte(val))
			c.Abort()
			return
		}

		success, err := rdb.Lock(c.Request.Context(), key, 2*time.Minute)
		if err != nil || !success {
			c.AbortWithStatusJSON(http.StatusConflict, gin.H{"error": "failed to lock request"})
			return
		}

		c.Set("idempotency_key", key)

		c.Next()
	}
}
