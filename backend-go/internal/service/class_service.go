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

type ClassService struct {
	classes *repository.ClassRepository
}

func NewClassService(classes *repository.ClassRepository) *ClassService {
	return &ClassService{classes: classes}
}

func (s *ClassService) List(ctx context.Context) ([]models.Class, error) {
	return s.classes.List(ctx)
}

func (s *ClassService) Create(ctx context.Context, name string, teacherID *int) (int, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return 0, utils.BadRequest("class name is required")
	}

	id, err := s.classes.Create(ctx, name, teacherID)
	if err != nil {
		if errors.Is(err, utils.ErrBadReference) {
			return 0, utils.BadRequest("that teacher does not exist")
		}
		return 0, fmt.Errorf("class service create: %w", err)
	}
	return id, nil
}

func (s *ClassService) Delete(ctx context.Context, id int) error {
	if err := s.classes.Delete(ctx, id); err != nil {
		if errors.Is(err, utils.ErrNotFound) {
			return utils.NotFound("class not found")
		}
		return fmt.Errorf("class service delete: %w", err)
	}
	return nil
}

func (s *ClassService) ListSubjects(ctx context.Context, classID int) ([]models.Subject, error) {
	return s.classes.ListSubjects(ctx, classID)
}

func (s *ClassService) AddSubject(ctx context.Context, classID int, name string) (int, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return 0, utils.BadRequest("subject name is required")
	}

	id, err := s.classes.CreateSubject(ctx, classID, name)
	if err != nil {
		if errors.Is(err, utils.ErrBadReference) {
			return 0, utils.BadRequest("that class does not exist")
		}
		return 0, fmt.Errorf("class service add subject: %w", err)
	}
	return id, nil
}
