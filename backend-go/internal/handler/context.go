package handler

import (
	"github.com/gin-gonic/gin"

	"github.com/ThisIsEmmanuel/school-management-system/backend-go/internal/middleware"
)

// currentUserID returns the id of the logged-in user.
func currentUserID(c *gin.Context) int {
	return c.GetInt(middleware.ContextUserID)
}

// currentRole returns the role of the logged-in user.
func currentRole(c *gin.Context) string {
	return c.GetString(middleware.ContextRole)
}
