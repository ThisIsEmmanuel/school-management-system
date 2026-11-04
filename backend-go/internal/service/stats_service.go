package service

import (
	"context"
	"fmt"
	"sync"

	"github.com/ThisIsEmmanuel/school-management-system/backend-go/internal/models"
	"github.com/ThisIsEmmanuel/school-management-system/backend-go/internal/repository"
)

type StatsService struct {
	stats *repository.StatsRepository
}

func NewStatsService(stats *repository.StatsRepository) *StatsService {
	return &StatsService{stats: stats}
}

// Dashboard counts students, classes, announcements and today's attendance.
//
// The four counts do not depend on each other, so each one runs in its own goroutine.
// Why this cannot deadlock:
//   - the errors channel has room for all four errors, so no goroutine ever waits to send;
//   - every goroutine calls wg.Done() with defer, so wg.Wait() always returns;
//   - each goroutine writes to a different field of result, so there is no data race.
func (s *StatsService) Dashboard(ctx context.Context) (*models.DashboardStats, error) {
	var (
		wg     sync.WaitGroup
		result models.DashboardStats
		errs   = make(chan error, 4)
	)

	wg.Add(4)

	go func() {
		defer wg.Done()
		n, err := s.stats.CountStudents(ctx)
		if err != nil {
			errs <- err
			return
		}
		result.Students = n
	}()

	go func() {
		defer wg.Done()
		n, err := s.stats.CountClasses(ctx)
		if err != nil {
			errs <- err
			return
		}
		result.Classes = n
	}()

	go func() {
		defer wg.Done()
		n, err := s.stats.CountAnnouncements(ctx)
		if err != nil {
			errs <- err
			return
		}
		result.Announcements = n
	}()

	go func() {
		defer wg.Done()
		n, err := s.stats.CountAttendanceToday(ctx)
		if err != nil {
			errs <- err
			return
		}
		result.AttendanceToday = n
	}()

	wg.Wait()
	close(errs)

	// Reading from a closed channel gives nil when no goroutine reported an error.
	if err := <-errs; err != nil {
		return nil, fmt.Errorf("stats service dashboard: %w", err)
	}
	return &result, nil
}
