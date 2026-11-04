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

type AttendanceService struct {
	attendance *repository.AttendanceRepository
	students   *repository.StudentRepository
}

func NewAttendanceService(attendance *repository.AttendanceRepository, students *repository.StudentRepository) *AttendanceService {
	return &AttendanceService{attendance: attendance, students: students}
}

func (s *AttendanceService) Mark(ctx context.Context, studentID, classID int, date, status string) error {
	if studentID <= 0 || classID <= 0 {
		return utils.BadRequest("student_id and class_id are required")
	}
	if _, err := time.Parse(dateLayout, date); err != nil {
		return utils.BadRequest("date must look like 2026-10-29")
	}
	if !models.ValidAttendanceStatus(status) {
		return utils.BadRequest("status must be present, absent or late")
	}

	if err := s.attendance.Mark(ctx, studentID, classID, date, status); err != nil {
		if errors.Is(err, utils.ErrBadReference) {
			return utils.BadRequest("that student or class does not exist")
		}
		return fmt.Errorf("attendance service mark: %w", err)
	}
	return nil
}

func (s *AttendanceService) ListByClass(ctx context.Context, classID int, date string) ([]models.ClassAttendance, error) {
	if _, err := time.Parse(dateLayout, date); err != nil {
		return nil, utils.BadRequest("date must look like 2026-10-29")
	}
	return s.attendance.ListByClass(ctx, classID, date)
}

// ListForStudent returns a student's attendance history. A student can only see their own.
func (s *AttendanceService) ListForStudent(ctx context.Context, callerID int, role string, studentID int) ([]models.StudentAttendance, error) {
	if err := checkStudentAccess(ctx, s.students, callerID, role, studentID); err != nil {
		return nil, err
	}
	return s.attendance.ListByStudent(ctx, studentID)
}
