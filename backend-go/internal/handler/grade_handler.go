package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/ThisIsEmmanuel/school-management-system/backend-go/internal/models"
	"github.com/ThisIsEmmanuel/school-management-system/backend-go/internal/service"
	"github.com/ThisIsEmmanuel/school-management-system/backend-go/internal/utils"
)

type GradeHandler struct {
	grades *service.GradeService
}

func NewGradeHandler(grades *service.GradeService) *GradeHandler {
	return &GradeHandler{grades: grades}
}

type addGradeRequest struct {
	StudentID int      `json:"student_id" binding:"required"`
	SubjectID int      `json:"subject_id" binding:"required"`
	Term      string   `json:"term" binding:"required"`
	Score     *float64 `json:"score" binding:"required"` // a pointer, so a score of 0 is accepted
	Remark    *string  `json:"remark"`
}

// Add handles POST /grades
func (h *GradeHandler) Add(c *gin.Context) {
	var req addGradeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, "student_id, subject_id, term and score are required")
		return
	}

	err := h.grades.Add(c.Request.Context(), models.AddGradeInput{
		StudentID: req.StudentID,
		SubjectID: req.SubjectID,
		Term:      req.Term,
		Score:     *req.Score,
		Remark:    req.Remark,
	})
	if err != nil {
		utils.RespondError(c, err)
		return
	}
	utils.Created(c, gin.H{"message": "grade saved"})
}

// ByStudent handles GET /grades/student/:studentId?term=...
func (h *GradeHandler) ByStudent(c *gin.Context) {
	studentID, err := utils.ParseIDParam(c, "studentId")
	if err != nil {
		utils.RespondError(c, err)
		return
	}

	grades, err := h.grades.ListForStudent(c.Request.Context(), currentUserID(c), currentRole(c), studentID, c.Query("term"))
	if err != nil {
		utils.RespondError(c, err)
		return
	}
	utils.Success(c, grades)
}
