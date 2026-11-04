package routes

import (
	"github.com/gin-gonic/gin"

	"github.com/ThisIsEmmanuel/school-management-system/backend-go/internal/handler"
	"github.com/ThisIsEmmanuel/school-management-system/backend-go/internal/middleware"
	"github.com/ThisIsEmmanuel/school-management-system/backend-go/internal/models"
)

func RegisterStudentRoutes(rg *gin.RouterGroup, h *handler.StudentHandler, auth gin.HandlerFunc) {
	g := rg.Group("/students", auth)

	adminOnly := middleware.RequireRoles(models.RoleAdmin)
	staff := middleware.RequireRoles(models.RoleAdmin, models.RoleTeacher)
	studentOnly := middleware.RequireRoles(models.RoleStudent)

	g.GET("", staff, h.List)
	g.GET("/me", studentOnly, h.Me)
	g.GET("/:id", h.Get)
	g.POST("", adminOnly, h.Create)
	g.PUT("/:id", adminOnly, h.Update)
	g.DELETE("/:id", adminOnly, h.Delete)
}
