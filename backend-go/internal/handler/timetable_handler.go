package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/ThisIsEmmanuel/school-management-system/backend-go/internal/models"
	"github.com/ThisIsEmmanuel/school-management-system/backend-go/internal/service"
	"github.com/ThisIsEmmanuel/school-management-system/backend-go/internal/utils"
)

type TimetableHandler struct {
	timetable *service.TimetableService
}

func NewTimetableHandler(timetable *service.TimetableService) *TimetableHandler {
	return &TimetableHandler{timetable: timetable}
}

type addTimetableRequest struct {
	ClassID   int    `json:"class_id" binding:"required"`
	SubjectID int    `json:"subject_id" binding:"required"`
	DayOfWeek string `json:"day_of_week" binding:"required"`
	StartTime string `json:"start_time" binding:"required"`
	EndTime   string `json:"end_time" binding:"required"`
}

// ByClass handles GET /timetable/class/:classId
func (h *TimetableHandler) ByClass(c *gin.Context) {
	classID, err := utils.ParseIDParam(c, "classId")
	if err != nil {
		utils.RespondError(c, err)
		return
	}

	entries, err := h.timetable.ListByClass(c.Request.Context(), classID)
	if err != nil {
		utils.RespondError(c, err)
		return
	}
	utils.Success(c, entries)
}

// Add handles POST /timetable
func (h *TimetableHandler) Add(c *gin.Context) {
	var req addTimetableRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, "class_id, subject_id, day_of_week, start_time and end_time are required")
		return
	}

	id, err := h.timetable.Add(c.Request.Context(), models.AddTimetableInput{
		ClassID:   req.ClassID,
		SubjectID: req.SubjectID,
		DayOfWeek: req.DayOfWeek,
		StartTime: req.StartTime,
		EndTime:   req.EndTime,
	})
	if err != nil {
		utils.RespondError(c, err)
		return
	}
	utils.Created(c, gin.H{"id": id})
}
