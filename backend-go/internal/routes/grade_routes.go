package routes

import (
	"github.com/gin-gonic/gin"

	"github.com/ThisIsEmmanuel/school-management-system/backend-go/internal/handler"
	"github.com/ThisIsEmmanuel/school-management-system/backend-go/internal/middleware"
	"github.com/ThisIsEmmanuel/school-management-system/backend-go/internal/models"
)

func RegisterGradeRoutes(rg *gin.RouterGroup, h *handler.GradeHandler, auth gin.HandlerFunc) {
	g := rg.Group("/grades", auth)

	staff := middleware.RequireRoles(models.RoleAdmin, models.RoleTeacher)

	g.POST("", staff, h.Add)
	g.GET("/student/:studentId", h.ByStudent)
}
