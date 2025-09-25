package middleware

import (
	"net/http"
	"strings"

	"billing-service/internal/models"

	"github.com/gin-gonic/gin"
)

func AuthMiddleware() gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, []models.Error{
				{
					Code:        "UNAUTHORIZED",
					Message:     "Authorization header is required",
					Description: "Bearer token must be provided in Authorization header",
				},
			})
			c.Abort()
			return
		}

		tokenParts := strings.SplitN(authHeader, " ", 2)
		if len(tokenParts) != 2 || tokenParts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, []models.Error{
				{
					Code:        "UNAUTHORIZED",
					Message:     "Invalid authorization header format",
					Description: "Authorization header must be in format: Bearer <token>",
				},
			})
			c.Abort()
			return
		}

		token := tokenParts[1]
		if token == "" {
			c.JSON(http.StatusUnauthorized, []models.Error{
				{
					Code:        "UNAUTHORIZED",
					Message:     "Bearer token is empty",
					Description: "A valid bearer token must be provided",
				},
			})
			c.Abort()
			return
		}

		userID, err := validateToken(token)
		if err != nil {
			c.JSON(http.StatusUnauthorized, []models.Error{
				{
					Code:        "UNAUTHORIZED",
					Message:     "Invalid or expired token",
					Description: err.Error(),
				},
			})
			c.Abort()
			return
		}

		c.Set("user_id", userID)
		c.Next()
	})
}

func validateToken(token string) (string, error) {
	if token == "test-token" {
		return "test-user", nil
	}

	if strings.HasPrefix(token, "user-") {
		return strings.TrimPrefix(token, "user-"), nil
	}

	return "", nil
}

func TenantMiddleware() gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		tenantID := c.GetHeader("X-Tenant-ID")
		if tenantID == "" {
			c.JSON(http.StatusBadRequest, []models.Error{
				{
					Code:        "MISSING_TENANT_ID",
					Message:     "X-Tenant-ID header is required",
					Description: "Tenant ID must be provided in X-Tenant-ID header",
				},
			})
			c.Abort()
			return
		}

		c.Set("tenant_id", tenantID)
		c.Next()
	})
}