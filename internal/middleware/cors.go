package middleware

import (
	"time"

	"github.com/gin-gonic/gin"

	"github.com/ai-gateway-hub/backend/internal/pkg/response"
)

// CORS returns a CORS middleware.
func CORS(allowOrigin string) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", allowOrigin)
		c.Header("Access-Control-Allow-Credentials", "true")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Accept, Authorization, X-Request-ID")
		c.Header("Access-Control-Max-Age", "86400")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}

// RequestID injects or propagates X-Request-ID header.
func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		requestID := c.GetHeader("X-Request-ID")
		if requestID == "" {
			requestID = generateRequestID()
		}
		c.Set("requestId", requestID)
		c.Header("X-Request-ID", requestID)
		c.Next()
	}
}

// Recovery recovers from panics and returns a 500 error.
func Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				response.Error(c, 500, "INTERNAL_ERROR", "服务器内部错误")
				c.Abort()
			}
		}()
		c.Next()
	}
}

// Logger logs each request with method, path, status, and duration.
func Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		duration := time.Since(start)

		status := c.Writer.Status()
		method := c.Request.Method
		path := c.Request.URL.Path

		if path != "/health" {
			gin.DefaultWriter.Write([]byte(
				time.Now().Format("2006-01-02 15:04:05") + " " +
					method + " " + path + " " +
					httpStatusColor(status) + " " +
					duration.String() + "\n",
			))
		}
	}
}

func httpStatusColor(status int) string {
	switch {
	case status >= 500:
		return "\033[31m" + formatStatus(status) + "\033[0m"
	case status >= 400:
		return "\033[33m" + formatStatus(status) + "\033[0m"
	case status >= 300:
		return "\033[36m" + formatStatus(status) + "\033[0m"
	default:
		return "\033[32m" + formatStatus(status) + "\033[0m"
	}
}

func formatStatus(status int) string {
	return string(rune(status/100+'0')) + string(rune((status%100)/10+'0')) + string(rune(status%10+'0'))
}

func generateRequestID() string {
	b := make([]byte, 8)
	for i := range b {
		b[i] = "0123456789abcdef"[time.Now().UnixNano()%16]
	}
	return string(b)
}
