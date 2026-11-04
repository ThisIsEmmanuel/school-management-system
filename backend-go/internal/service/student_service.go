package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/ThisIsEmmanuel/school-management-system/backend-go/internal/models"
	"github.com/ThisIsEmmanuel/school-management-system/backend-go/internal/repository"
	"github.com/ThisIsEmmanuel/school-management-system/backend-go/internal/utils"
)

const dateLayout = "2006-01-02"

type StudentService struct {
	students *repository.StudentRepository
}

func NewStudentService(students *repository.StudentRepository) *StudentService {
	return &StudentService{students: students}
}

func (s *StudentService) List(ctx context.Context) ([]models.Student, error) {
	return s.students.List(ctx)
}

// GetMine returns the record that belongs to the logged-in student.
func (s *StudentService) GetMine(ctx context.Context, userID int) (*models.Student, error) {
	student, err := s.students.GetByUserID(ctx, userID)
	if err != nil {
		if errors.Is(err, utils.ErrNotFound) {
			return nil, utils.NotFound("no student record is linked to this account")
		}
		return nil, fmt.Errorf("student service get mine: %w", err)
	}
	return student, nil
}

// GetByID returns one student. A student can only open their own record.
func (s *StudentService) GetByID(ctx context.Context, callerID int, role string, id int) (*models.Student, error) {
	student, err := s.students.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, utils.ErrNotFound) {
			return nil, utils.NotFound("student not found")
		}
		return nil, fmt.Errorf("student service get: %w", err)
	}

	if role == models.RoleStudent && student.UserID != callerID {
		return nil, utils.Forbidden("you can only view your own record")
	}
	return student, nil
}

func (s *StudentService) Create(ctx context.Context, in models.CreateStudentInput) (int, error) {
	in.AdmissionNo = strings.TrimSpace(in.AdmissionNo)
	if in.UserID <= 0 || in.AdmissionNo == "" {
		return 0, utils.BadRequest("user_id and admission_no are required")
	}

	// Blank form fields become NULL in the database.
	in.DateOfBirth = utils.EmptyToNil(in.DateOfBirth)
	in.GuardianName = utils.EmptyToNil(in.GuardianName)
	in.GuardianPhone = utils.EmptyToNil(in.GuardianPhone)
	in.PhotoURL = utils.EmptyToNil(in.PhotoURL)

	if in.DateOfBirth != nil {
		if _, err := time.Parse(dateLayout, *in.DateOfBirth); err != nil {
			return 0, utils.BadRequest("date of birth must look like 2008-05-21")
		}
	}

	id, err := s.students.Create(ctx, in)
	if err != nil {
		if errors.Is(err, utils.ErrConflict) {
			return 0, utils.Conflict("this user already has a student record, or the admission number is taken")
		}
		if errors.Is(err, utils.ErrBadReference) {
			return 0, utils.BadRequest("that user or class does not exist")
		}
		return 0, fmt.Errorf("student service create: %w", err)
	}
	return id, nil
}

func (s *StudentService) Update(ctx context.Context, id int, in models.UpdateStudentInput) error {
	in.GuardianName = utils.EmptyToNil(in.GuardianName)
	in.GuardianPhone = utils.EmptyToNil(in.GuardianPhone)
	in.PhotoURL = utils.EmptyToNil(in.PhotoURL)

	if err := s.students.Update(ctx, id, in); err != nil {
		if errors.Is(err, utils.ErrNotFound) {
			return utils.NotFound("student not found")
		}
		if errors.Is(err, utils.ErrBadReference) {
			return utils.BadRequest("that class does not exist")
		}
		return fmt.Errorf("student service update: %w", err)
	}
	return nil
}

func (s *StudentService) Delete(ctx context.Context, id int) error {
	if err := s.students.Delete(ctx, id); err != nil {
		if errors.Is(err, utils.ErrNotFound) {
			return utils.NotFound("student not found")
		}
		return fmt.Errorf("student service delete: %w", err)
	}
	return nil
}
