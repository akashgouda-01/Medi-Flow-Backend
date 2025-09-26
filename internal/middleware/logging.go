package middleware

import "github.com/gin-gonic/gin"

// LoggingMiddleware uses Gin's default logger.
func LoggingMiddleware() gin.HandlerFunc {
	return gin.Logger()
}