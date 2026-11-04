package routes

import (
	"github.com/gin-gonic/gin"

	"github.com/ThisIsEmmanuel/school-management-system/backend-go/internal/handler"
	"github.com/ThisIsEmmanuel/school-management-system/backend-go/internal/middleware"
	"github.com/ThisIsEmmanuel/school-management-system/backend-go/internal/models"
)

func RegisterTimetableRoutes(rg *gin.RouterGroup, h *handler.TimetableHandler, auth gin.HandlerFunc) {
	g := rg.Group("/timetable", auth)

	staff := middleware.RequireRoles(models.RoleAdmin, models.RoleTeacher)

	g.GET("/class/:classId", h.ByClass)
	g.POST("", staff, h.Add)
}
