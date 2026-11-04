package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/ThisIsEmmanuel/school-management-system/backend-go/internal/utils"
)

// Keys used to store the logged-in user's details for the rest of the request.
const (
	ContextUserID = "userId"
	ContextRole   = "role"
	ContextEmail  = "email"
)

// AuthMiddleware checks the login token and stores who is calling.
func AuthMiddleware(jwtSecret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if !strings.HasPrefix(header, "Bearer ") {
			utils.Error(c, http.StatusUnauthorized, "no token provided")
			c.Abort()
			return
		}

		claims, err := utils.VerifyToken(jwtSecret, strings.TrimPrefix(header, "Bearer "))
		if err != nil {
			utils.Error(c, http.StatusUnauthorized, "invalid or expired token")
			c.Abort()
			return
		}

		c.Set(ContextUserID, claims.UserID)
		c.Set(ContextRole, claims.Role)
		c.Set(ContextEmail, claims.Email)
		c.Next()
	}
}
