package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/ThisIsEmmanuel/school-management-system/backend-go/internal/models"
	"github.com/ThisIsEmmanuel/school-management-system/backend-go/internal/repository"
	"github.com/ThisIsEmmanuel/school-management-system/backend-go/internal/utils"
)

type GradeService struct {
	grades   *repository.GradeRepository
	students *repository.StudentRepository
}

func NewGradeService(grades *repository.GradeRepository, students *repository.StudentRepository) *GradeService {
	return &GradeService{grades: grades, students: students}
}

func (s *GradeService) Add(ctx context.Context, in models.AddGradeInput) error {
	in.Term = strings.TrimSpace(in.Term)
	in.Remark = utils.EmptyToNil(in.Remark)

	if in.StudentID <= 0 || in.SubjectID <= 0 || in.Term == "" {
		return utils.BadRequest("student_id, subject_id, term and score are required")
	}
	if in.Score < 0 || in.Score > 100 {
		return utils.BadRequest("score must be between 0 and 100")
	}

	if err := s.grades.Create(ctx, in); err != nil {
		if errors.Is(err, utils.ErrBadReference) {
			return utils.BadRequest("that student or subject does not exist")
		}
		return fmt.Errorf("grade service add: %w", err)
	}
	return nil
}

// ListForStudent returns a student's grades. A student can only see their own.
func (s *GradeService) ListForStudent(ctx context.Context, callerID int, role string, studentID int, term string) ([]models.Grade, error) {
	if err := checkStudentAccess(ctx, s.students, callerID, role, studentID); err != nil {
		return nil, err
	}
	return s.grades.ListByStudent(ctx, studentID, strings.TrimSpace(term))
}
