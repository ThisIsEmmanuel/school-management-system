package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/ThisIsEmmanuel/school-management-system/backend-go/internal/models"
	"github.com/ThisIsEmmanuel/school-management-system/backend-go/internal/service"
	"github.com/ThisIsEmmanuel/school-management-system/backend-go/internal/utils"
)

type StudentHandler struct {
	students *service.StudentService
}

func NewStudentHandler(students *service.StudentService) *StudentHandler {
	return &StudentHandler{students: students}
}

type createStudentRequest struct {
	UserID        int     `json:"user_id" binding:"required"`
	ClassID       *int    `json:"class_id"`
	AdmissionNo   string  `json:"admission_no" binding:"required"`
	DateOfBirth   *string `json:"date_of_birth"`
	GuardianName  *string `json:"guardian_name"`
	GuardianPhone *string `json:"guardian_phone"`
	PhotoURL      *string `json:"photo_url"`
}

type updateStudentRequest struct {
	ClassID       *int    `json:"class_id"`
	GuardianName  *string `json:"guardian_name"`
	GuardianPhone *string `json:"guardian_phone"`
	PhotoURL      *string `json:"photo_url"`
}

// List handles GET /students
func (h *StudentHandler) List(c *gin.Context) {
	students, err := h.students.List(c.Request.Context())
	if err != nil {
		utils.RespondError(c, err)
		return
	}
	utils.Success(c, students)
}

// Me handles GET /students/me
func (h *StudentHandler) Me(c *gin.Context) {
	student, err := h.students.GetMine(c.Request.Context(), currentUserID(c))
	if err != nil {
		utils.RespondError(c, err)
		return
	}
	utils.Success(c, student)
}

// Get handles GET /students/:id
func (h *StudentHandler) Get(c *gin.Context) {
	id, err := utils.ParseIDParam(c, "id")
	if err != nil {
		utils.RespondError(c, err)
		return
	}

	student, err := h.students.GetByID(c.Request.Context(), currentUserID(c), currentRole(c), id)
	if err != nil {
		utils.RespondError(c, err)
		return
	}
	utils.Success(c, student)
}

// Create handles POST /students
func (h *StudentHandler) Create(c *gin.Context) {
	var req createStudentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, "user_id and admission_no are required")
		return
	}

	id, err := h.students.Create(c.Request.Context(), models.CreateStudentInput{
		UserID:        req.UserID,
		ClassID:       req.ClassID,
		AdmissionNo:   req.AdmissionNo,
		DateOfBirth:   req.DateOfBirth,
		GuardianName:  req.GuardianName,
		GuardianPhone: req.GuardianPhone,
		PhotoURL:      req.PhotoURL,
	})
	if err != nil {
		utils.RespondError(c, err)
		return
	}
	utils.Created(c, gin.H{"id": id})
}

// Update handles PUT /students/:id
func (h *StudentHandler) Update(c *gin.Context) {
	id, err := utils.ParseIDParam(c, "id")
	if err != nil {
		utils.RespondError(c, err)
		return
	}

	var req updateStudentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, "invalid request")
		return
	}

	err = h.students.Update(c.Request.Context(), id, models.UpdateStudentInput{
		ClassID:       req.ClassID,
		GuardianName:  req.GuardianName,
		GuardianPhone: req.GuardianPhone,
		PhotoURL:      req.PhotoURL,
	})
	if err != nil {
		utils.RespondError(c, err)
		return
	}
	utils.Success(c, gin.H{"message": "student updated"})
}

// Delete handles DELETE /students/:id
func (h *StudentHandler) Delete(c *gin.Context) {
	id, err := utils.ParseIDParam(c, "id")
	if err != nil {
		utils.RespondError(c, err)
		return
	}

	if err := h.students.Delete(c.Request.Context(), id); err != nil {
		utils.RespondError(c, err)
		return
	}
	utils.Success(c, gin.H{"message": "student deleted"})
}
