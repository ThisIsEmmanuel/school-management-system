package handler

import (
	"github.com/gin-gonic/gin"

	"github.com/ThisIsEmmanuel/school-management-system/backend-go/internal/service"
	"github.com/ThisIsEmmanuel/school-management-system/backend-go/internal/utils"
)

type StatsHandler struct {
	stats *service.StatsService
}

func NewStatsHandler(stats *service.StatsService) *StatsHandler {
	return &StatsHandler{stats: stats}
}

// Dashboard handles GET /stats
func (h *StatsHandler) Dashboard(c *gin.Context) {
	stats, err := h.stats.Dashboard(c.Request.Context())
	if err != nil {
		utils.RespondError(c, err)
		return
	}
	utils.Success(c, stats)
}
