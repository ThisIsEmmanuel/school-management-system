package routes

import (
	"github.com/gin-gonic/gin"

	"github.com/ThisIsEmmanuel/school-management-system/backend-go/internal/handler"
	"github.com/ThisIsEmmanuel/school-management-system/backend-go/internal/middleware"
	"github.com/ThisIsEmmanuel/school-management-system/backend-go/internal/models"
)

func RegisterStatsRoutes(rg *gin.RouterGroup, h *handler.StatsHandler, auth gin.HandlerFunc) {
	g := rg.Group("/stats", auth)

	staff := middleware.RequireRoles(models.RoleAdmin, models.RoleTeacher)

	g.GET("", staff, h.Dashboard)
}
