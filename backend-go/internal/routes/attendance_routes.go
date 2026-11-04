package routes

import (
	"github.com/gin-gonic/gin"

	"github.com/ThisIsEmmanuel/school-management-system/backend-go/internal/handler"
	"github.com/ThisIsEmmanuel/school-management-system/backend-go/internal/middleware"
	"github.com/ThisIsEmmanuel/school-management-system/backend-go/internal/models"
)

func RegisterAttendanceRoutes(rg *gin.RouterGroup, h *handler.AttendanceHandler, auth gin.HandlerFunc) {
	g := rg.Group("/attendance", auth)

	staff := middleware.RequireRoles(models.RoleAdmin, models.RoleTeacher)

	g.POST("", staff, h.Mark)
	g.GET("/class/:classId", staff, h.ByClass)
	g.GET("/student/:studentId", h.ByStudent)
}
