package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/ThisIsEmmanuel/school-management-system/backend-go/internal/models"
	"github.com/ThisIsEmmanuel/school-management-system/backend-go/internal/repository"
	"github.com/ThisIsEmmanuel/school-management-system/backend-go/internal/utils"
)

type AnnouncementService struct {
	announcements *repository.AnnouncementRepository
}

func NewAnnouncementService(announcements *repository.AnnouncementRepository) *AnnouncementService {
	return &AnnouncementService{announcements: announcements}
}

func (s *AnnouncementService) List(ctx context.Context) ([]models.Announcement, error) {
	return s.announcements.List(ctx)
}

func (s *AnnouncementService) Create(ctx context.Context, title, body string, postedBy int) (int, error) {
	title = strings.TrimSpace(title)
	body = strings.TrimSpace(body)
	if title == "" || body == "" {
		return 0, utils.BadRequest("title and body are required")
	}

	id, err := s.announcements.Create(ctx, title, body, postedBy)
	if err != nil {
		return 0, fmt.Errorf("announcement service create: %w", err)
	}
	return id, nil
}
