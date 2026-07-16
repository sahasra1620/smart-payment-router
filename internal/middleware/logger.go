package middleware

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/SPR/smart-payment-router/internal/utils"
	"go.uber.org/zap"
)

// RequestLogger is a Gin middleware that logs every HTTP request using Zap.
func RequestLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		query := c.Request.URL.RawQuery

		c.Next()

		latency := time.Since(start)
		status := c.Writer.Status()

		fields := []zap.Field{
			zap.Int("status", status),
			zap.String("method", c.Request.Method),
			zap.String("path", path),
			zap.String("query", query),
			zap.String("ip", c.ClientIP()),
			zap.Duration("latency", latency),
			zap.String("user_agent", c.Request.UserAgent()),
		}

		if len(c.Errors) > 0 {
			for _, e := range c.Errors.Errors() {
				utils.Log.Error("request error", append(fields, zap.String("error", e))...)
			}
			return
		}

		if status >= 500 {
			utils.Log.Error("server error", fields...)
		} else if status >= 400 {
			utils.Log.Warn("client error", fields...)
		} else {
			utils.Log.Info("request", fields...)
		}
	}
}
