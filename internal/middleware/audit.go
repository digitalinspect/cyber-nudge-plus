package middleware

import (
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/digitalinspect/cyber-nudge-plus/internal/db"
	"github.com/digitalinspect/cyber-nudge-plus/internal/models"
)

func AuditLogMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		// Only log mutating operations or sensitive reads
		method := c.Request.Method
		if method == "GET" && c.Request.URL.Path != "/api/dashboard/stats" {
			return
		}

		userID, _ := c.Get("user_id")
		username, _ := c.Get("username")

		uid := uint(0)
		if id, ok := userID.(uint); ok {
			uid = id
		} else if f, ok := userID.(float64); ok {
			uid = uint(f)
		}

		uname := ""
		if u, ok := username.(string); ok {
			uname = u
		}

		details := fmt.Sprintf("%s %s | Status: %d", method, c.Request.URL.Path, c.Writer.Status())

		log := models.AuditLog{
			UserID:    uid,
			Username:  uname,
			Action:    method,
			Resource:  c.Request.URL.Path,
			Details:   details,
			IPAddress: c.ClientIP(),
			Timestamp: time.Now(),
		}
		db.DB.Create(&log)
	}
}
