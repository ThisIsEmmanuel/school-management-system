package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/ThisIsEmmanuel/school-management-system/backend-go/internal/service"
	"github.com/ThisIsEmmanuel/school-management-system/backend-go/internal/utils"
)

type AttendanceHandler struct {
	attendance *service.AttendanceService
}

func NewAttendanceHandler(attendance *service.AttendanceService) *AttendanceHandler {
	return &AttendanceHandler{attendance: attendance}
}

type markAttendanceRequest struct {
	StudentID int    `json:"student_id" binding:"required"`
	ClassID   int    `json:"class_id" binding:"required"`
	Date      string `json:"date" binding:"required"`
	Status    string `json:"status" binding:"required"`
}

// Mark handles POST /attendance
func (h *AttendanceHandler) Mark(c *gin.Context) {
	var req markAttendanceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, "student_id, class_id, date and status are required")
		return
	}

	if err := h.attendance.Mark(c.Request.Context(), req.StudentID, req.ClassID, req.Date, req.Status); err != nil {
		utils.RespondError(c, err)
		return
	}
	utils.Created(c, gin.H{"message": "attendance saved"})
}

// ByClass handles GET /attendance/class/:classId?date=YYYY-MM-DD
func (h *AttendanceHandler) ByClass(c *gin.Context) {
	classID, err := utils.ParseIDParam(c, "classId")
	if err != nil {
		utils.RespondError(c, err)
		return
	}

	date := c.Query("date")
	if date == "" {
		utils.Error(c, http.StatusBadRequest, "date query parameter is required")
		return
	}

	records, err := h.attendance.ListByClass(c.Request.Context(), classID, date)
	if err != nil {
		utils.RespondError(c, err)
		return
	}
	utils.Success(c, records)
}

// ByStudent handles GET /attendance/student/:studentId
func (h *AttendanceHandler) ByStudent(c *gin.Context) {
	studentID, err := utils.ParseIDParam(c, "studentId")
	if err != nil {
		utils.RespondError(c, err)
		return
	}

	records, err := h.attendance.ListForStudent(c.Request.Context(), currentUserID(c), currentRole(c), studentID)
	if err != nil {
		utils.RespondError(c, err)
		return
	}
	utils.Success(c, records)
}
