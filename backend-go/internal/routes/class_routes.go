package routes

import (
	"github.com/gin-gonic/gin"

	"github.com/ThisIsEmmanuel/school-management-system/backend-go/internal/handler"
	"github.com/ThisIsEmmanuel/school-management-system/backend-go/internal/middleware"
	"github.com/ThisIsEmmanuel/school-management-system/backend-go/internal/models"
)

func RegisterClassRoutes(rg *gin.RouterGroup, h *handler.ClassHandler, auth gin.HandlerFunc) {
	g := rg.Group("/classes", auth)

	adminOnly := middleware.RequireRoles(models.RoleAdmin)
	staff := middleware.RequireRoles(models.RoleAdmin, models.RoleTeacher)

	g.GET("", h.List)
	g.POST("", adminOnly, h.Create)
	g.DELETE("/:id", adminOnly, h.Delete)
	g.GET("/:id/subjects", h.ListSubjects)
	g.POST("/:id/subjects", staff, h.AddSubject)
}
