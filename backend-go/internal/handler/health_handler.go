package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// HealthChecker tells whether the database is reachable.
// The worker's database monitor provides this.
type HealthChecker interface {
	Healthy() bool
}

type HealthHandler struct {
	checker HealthChecker
}

func NewHealthHandler(checker HealthChecker) *HealthHandler {
	return &HealthHandler{checker: checker}
}

// Check handles GET /health. It answers 200 when everything works and 503 when the database is down.
func (h *HealthHandler) Check(c *gin.Context) {
	if !h.checker.Healthy() {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"status":   "degraded",
			"database": "down",
			"message":  "the API is running but the database is not reachable",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":   "ok",
		"database": "up",
		"message":  "School Management System API is running",
	})
}
