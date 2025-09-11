package handlers

import (
	"net/http"
	"time"
	"github.com/gin-gonic/gin"
)

var requestCounts = make(map[string]int)
const maxRequestsPerMinute = 60

func RateLimiter() gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()
		requestCounts[ip]++
		if requestCounts[ip] > maxRequestsPerMinute {
			c.JSON(http.StatusTooManyRequests, gin.H{"error": "Terlalu banyak permintaan, tunggu sebentar."})
			c.Abort()
			return
		}
		go func() {
			time.Sleep(time.Minute)
			requestCounts[ip] = 0
		}()
		c.Next()
	}
}
