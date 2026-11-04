package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/ThisIsEmmanuel/school-management-system/backend-go/internal/models"
	"github.com/ThisIsEmmanuel/school-management-system/backend-go/internal/repository"
	"github.com/ThisIsEmmanuel/school-management-system/backend-go/internal/utils"
)

const timeLayout = "15:04"

var schoolDays = map[string]bool{
	"Monday": true, "Tuesday": true, "Wednesday": true, "Thursday": true, "Friday": true,
}

type TimetableService struct {
	timetable *repository.TimetableRepository
}

func NewTimetableService(timetable *repository.TimetableRepository) *TimetableService {
	return &TimetableService{timetable: timetable}
}

func (s *TimetableService) ListByClass(ctx context.Context, classID int) ([]models.TimetableEntry, error) {
	return s.timetable.ListByClass(ctx, classID)
}

func (s *TimetableService) Add(ctx context.Context, in models.AddTimetableInput) (int, error) {
	if in.ClassID <= 0 || in.SubjectID <= 0 {
		return 0, utils.BadRequest("class_id and subject_id are required")
	}
	if !schoolDays[in.DayOfWeek] {
		return 0, utils.BadRequest("day must be Monday to Friday")
	}

	start, err := time.Parse(timeLayout, in.StartTime)
	if err != nil {
		return 0, utils.BadRequest("start time must look like 09:00")
	}
	end, err := time.Parse(timeLayout, in.EndTime)
	if err != nil {
		return 0, utils.BadRequest("end time must look like 10:00")
	}
	if !end.After(start) {
		return 0, utils.BadRequest("end time must be after start time")
	}

	id, err := s.timetable.Create(ctx, in)
	if err != nil {
		if errors.Is(err, utils.ErrBadReference) {
			return 0, utils.BadRequest("that class or subject does not exist")
		}
		return 0, fmt.Errorf("timetable service add: %w", err)
	}
	return id, nil
}
