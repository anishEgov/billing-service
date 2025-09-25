package middleware

import (
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func CORSMiddleware() gin.HandlerFunc {
	return cors.New(cors.Config{
		AllowOrigins: []string{
			"http://localhost:3000",
			"http://localhost:8080",
			"https://api.example.com",
			"https://staging-api.example.com",
		},
		AllowMethods: []string{
			"GET",
			"POST",
			"PUT",
			"PATCH",
			"DELETE",
			"OPTIONS",
		},
		AllowHeaders: []string{
			"Origin",
			"Content-Type",
			"Accept",
			"Authorization",
			"X-Request-ID",
			"X-Correlation-ID",
			"X-Tenant-ID",
			"X-Client-ID",
			"X-Client-Secret",
			"X-Timestamp",
			"X-Forwarded-For",
			"User-Agent",
			"Idempotency-Key",
		},
		ExposeHeaders: []string{
			"X-Response-Time",
			"X-Response-Timestamp",
			"X-Request-ID",
			"X-Correlation-ID",
			"X-Tenant-ID",
			"X-Rate-Limit",
			"X-Rate-Limit-Remaining",
			"X-Rate-Limit-Reset",
		},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	})
}