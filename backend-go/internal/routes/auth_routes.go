package routes

import (
	"github.com/gin-gonic/gin"

	"github.com/ThisIsEmmanuel/school-management-system/backend-go/internal/handler"
	"github.com/ThisIsEmmanuel/school-management-system/backend-go/internal/middleware"
	"github.com/ThisIsEmmanuel/school-management-system/backend-go/internal/models"
)

func RegisterAuthRoutes(rg *gin.RouterGroup, h *handler.AuthHandler, auth gin.HandlerFunc) {
	g := rg.Group("/auth")

	g.POST("/login", h.Login)
	g.POST("/register", auth, middleware.RequireRoles(models.RoleAdmin), h.Register)
	g.POST("/change-password", auth, h.ChangePassword)
}
