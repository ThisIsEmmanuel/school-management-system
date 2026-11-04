package routes

import (
	"github.com/gin-gonic/gin"

	"github.com/ThisIsEmmanuel/school-management-system/backend-go/internal/handler"
	"github.com/ThisIsEmmanuel/school-management-system/backend-go/internal/middleware"
	"github.com/ThisIsEmmanuel/school-management-system/backend-go/internal/models"
)

func RegisterAnnouncementRoutes(rg *gin.RouterGroup, h *handler.AnnouncementHandler, auth gin.HandlerFunc) {
	g := rg.Group("/announcements", auth)

	adminOnly := middleware.RequireRoles(models.RoleAdmin)

	g.GET("", h.List)
	g.POST("", adminOnly, h.Create)
}
