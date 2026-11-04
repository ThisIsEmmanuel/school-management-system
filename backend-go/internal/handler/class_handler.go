package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/ThisIsEmmanuel/school-management-system/backend-go/internal/service"
	"github.com/ThisIsEmmanuel/school-management-system/backend-go/internal/utils"
)

type ClassHandler struct {
	classes *service.ClassService
}

func NewClassHandler(classes *service.ClassService) *ClassHandler {
	return &ClassHandler{classes: classes}
}

type createClassRequest struct {
	Name      string `json:"name" binding:"required"`
	TeacherID *int   `json:"teacher_id"`
}

type createSubjectRequest struct {
	Name string `json:"name" binding:"required"`
}

// List handles GET /classes
func (h *ClassHandler) List(c *gin.Context) {
	classes, err := h.classes.List(c.Request.Context())
	if err != nil {
		utils.RespondError(c, err)
		return
	}
	utils.Success(c, classes)
}

// Create handles POST /classes
func (h *ClassHandler) Create(c *gin.Context) {
	var req createClassRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, "class name is required")
		return
	}

	id, err := h.classes.Create(c.Request.Context(), req.Name, req.TeacherID)
	if err != nil {
		utils.RespondError(c, err)
		return
	}
	utils.Created(c, gin.H{"id": id})
}

// Delete handles DELETE /classes/:id
func (h *ClassHandler) Delete(c *gin.Context) {
	id, err := utils.ParseIDParam(c, "id")
	if err != nil {
		utils.RespondError(c, err)
		return
	}

	if err := h.classes.Delete(c.Request.Context(), id); err != nil {
		utils.RespondError(c, err)
		return
	}
	utils.Success(c, gin.H{"message": "class deleted"})
}

// ListSubjects handles GET /classes/:id/subjects
func (h *ClassHandler) ListSubjects(c *gin.Context) {
	id, err := utils.ParseIDParam(c, "id")
	if err != nil {
		utils.RespondError(c, err)
		return
	}

	subjects, err := h.classes.ListSubjects(c.Request.Context(), id)
	if err != nil {
		utils.RespondError(c, err)
		return
	}
	utils.Success(c, subjects)
}

// AddSubject handles POST /classes/:id/subjects
func (h *ClassHandler) AddSubject(c *gin.Context) {
	id, err := utils.ParseIDParam(c, "id")
	if err != nil {
		utils.RespondError(c, err)
		return
	}

	var req createSubjectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, "subject name is required")
		return
	}

	subjectID, err := h.classes.AddSubject(c.Request.Context(), id, req.Name)
	if err != nil {
		utils.RespondError(c, err)
		return
	}
	utils.Created(c, gin.H{"id": subjectID})
}
