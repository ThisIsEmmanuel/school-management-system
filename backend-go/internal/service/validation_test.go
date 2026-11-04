package service

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/ThisIsEmmanuel/school-management-system/backend-go/internal/models"
	"github.com/ThisIsEmmanuel/school-management-system/backend-go/internal/utils"
)

// These tests check the business rules. They stop before the database is used,
// so they do not need a database. That is one benefit of keeping rules in the service layer.

func expectBadRequest(t *testing.T, err error) {
	t.Helper()

	var appErr *utils.AppError
	if !errors.As(err, &appErr) {
		t.Fatalf("expected a validation error, got %v", err)
	}
	if appErr.Status != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", appErr.Status)
	}
}

func TestGradeRejectsScoreAbove100(t *testing.T) {
	s := NewGradeService(nil, nil)
	err := s.Add(context.Background(), models.AddGradeInput{StudentID: 1, SubjectID: 1, Term: "1st Term", Score: 150})
	expectBadRequest(t, err)
}

func TestAttendanceRejectsUnknownStatus(t *testing.T) {
	s := NewAttendanceService(nil, nil)
	err := s.Mark(context.Background(), 1, 1, "2026-10-29", "sleeping")
	expectBadRequest(t, err)
}

func TestAttendanceRejectsBadDate(t *testing.T) {
	s := NewAttendanceService(nil, nil)
	err := s.Mark(context.Background(), 1, 1, "29/10/2026", "present")
	expectBadRequest(t, err)
}

func TestTimetableRejectsWeekend(t *testing.T) {
	s := NewTimetableService(nil)
	_, err := s.Add(context.Background(), models.AddTimetableInput{
		ClassID: 1, SubjectID: 1, DayOfWeek: "Saturday", StartTime: "09:00", EndTime: "10:00",
	})
	expectBadRequest(t, err)
}

func TestTimetableRejectsEndBeforeStart(t *testing.T) {
	s := NewTimetableService(nil)
	_, err := s.Add(context.Background(), models.AddTimetableInput{
		ClassID: 1, SubjectID: 1, DayOfWeek: "Monday", StartTime: "10:00", EndTime: "09:00",
	})
	expectBadRequest(t, err)
}

func TestRegisterRejectsUnknownRole(t *testing.T) {
	s := NewAuthService(nil, "secret")
	_, err := s.Register(context.Background(), "Ada", "ada@school.com", "password1", "principal")
	expectBadRequest(t, err)
}
