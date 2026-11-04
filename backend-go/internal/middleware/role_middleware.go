package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/ThisIsEmmanuel/school-management-system/backend-go/internal/utils"
)

// RequireRoles only lets users with one of the given roles continue.
// Use it after AuthMiddleware.
func RequireRoles(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		role := c.GetString(ContextRole)

		for _, allowed := range roles {
			if role == allowed {
				c.Next()
				return
			}
		}

		utils.Error(c, http.StatusForbidden, "you do not have permission to do this")
		c.Abort()
	}
}
