package middleware

import (
	"fmt"
	"time"

	"billing-service/pkg/logger"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func HeadersMiddleware() gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		requestID := c.GetHeader("X-Request-ID")
		if requestID == "" {
			requestID = uuid.New().String()
		}

		correlationID := c.GetHeader("X-Correlation-ID")
		if correlationID == "" {
			correlationID = requestID
		}

		tenantID := c.GetHeader("X-Tenant-ID")
		userAgent := c.GetHeader("User-Agent")
		forwardedFor := c.GetHeader("X-Forwarded-For")
		clientID := c.GetHeader("X-Client-ID")
		clientSecret := c.GetHeader("X-Client-Secret")
		timestamp := c.GetHeader("X-Timestamp")

		c.Set("request_id", requestID)
		c.Set("correlation_id", correlationID)
		c.Set("tenant_id", tenantID)
		c.Set("user_agent", userAgent)
		c.Set("forwarded_for", forwardedFor)
		c.Set("client_id", clientID)
		c.Set("client_secret", clientSecret)
		c.Set("timestamp", timestamp)

		log := logger.FromContext(c.Request.Context())
		enhancedLog := log.WithFields(map[string]interface{}{
			"request_id":     requestID,
			"correlation_id": correlationID,
			"tenant_id":      tenantID,
			"method":         c.Request.Method,
			"path":           c.Request.URL.Path,
			"user_agent":     userAgent,
			"forwarded_for":  forwardedFor,
		})

		c.Set("logger", enhancedLog)

		startTime := time.Now()
		c.Next()
		duration := time.Since(startTime)

		c.Header("X-Response-Time", fmt.Sprintf("%dms", duration.Milliseconds()))
		c.Header("X-Response-Timestamp", time.Now().Format(time.RFC3339))
		c.Header("X-Request-ID", requestID)
		c.Header("X-Correlation-ID", correlationID)
		if tenantID != "" {
			c.Header("X-Tenant-ID", tenantID)
		}
		c.Header("X-Rate-Limit", "1000")
		c.Header("X-Rate-Limit-Remaining", "999")
		c.Header("X-Rate-Limit-Reset", fmt.Sprintf("%d", time.Now().Add(time.Hour).Unix()))

		enhancedLog.Info("Request completed",
			"status", c.Writer.Status(),
			"duration_ms", duration.Milliseconds(),
		)
	})
}