package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

type StatsRepository struct {
	db *pgxpool.Pool
}

func NewStatsRepository(db *pgxpool.Pool) *StatsRepository {
	return &StatsRepository{db: db}
}

func (r *StatsRepository) CountStudents(ctx context.Context) (int, error) {
	return r.count(ctx, `SELECT COUNT(*) FROM students`)
}

func (r *StatsRepository) CountClasses(ctx context.Context) (int, error) {
	return r.count(ctx, `SELECT COUNT(*) FROM classes`)
}

func (r *StatsRepository) CountAnnouncements(ctx context.Context) (int, error) {
	return r.count(ctx, `SELECT COUNT(*) FROM announcements`)
}

func (r *StatsRepository) CountAttendanceToday(ctx context.Context) (int, error) {
	return r.count(ctx, `SELECT COUNT(*) FROM attendance WHERE date = CURRENT_DATE`)
}

func (r *StatsRepository) count(ctx context.Context, query string) (int, error) {
	var n int
	if err := r.db.QueryRow(ctx, query).Scan(&n); err != nil {
		return 0, fmt.Errorf("stats repo count: %w", translateError(err))
	}
	return n, nil
}
