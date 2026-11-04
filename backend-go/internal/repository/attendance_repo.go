package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ThisIsEmmanuel/school-management-system/backend-go/internal/models"
)

type AttendanceRepository struct {
	db *pgxpool.Pool
}

func NewAttendanceRepository(db *pgxpool.Pool) *AttendanceRepository {
	return &AttendanceRepository{db: db}
}

// Mark saves a student's attendance for a day. Saving the same day again updates the status.
func (r *AttendanceRepository) Mark(ctx context.Context, studentID, classID int, date, status string) error {
	_, err := r.db.Exec(ctx,
		`INSERT INTO attendance (student_id, class_id, date, status)
		 VALUES ($1, $2, $3::date, $4)
		 ON CONFLICT (student_id, date) DO UPDATE SET status = EXCLUDED.status`,
		studentID, classID, date, status,
	)
	if err != nil {
		return fmt.Errorf("attendance repo mark: %w", translateError(err))
	}
	return nil
}

func (r *AttendanceRepository) ListByClass(ctx context.Context, classID int, date string) ([]models.ClassAttendance, error) {
	rows, err := r.db.Query(ctx,
		`SELECT a.id, a.status, s.id, u.full_name
		 FROM attendance a
		 JOIN students s ON a.student_id = s.id
		 JOIN users u ON s.user_id = u.id
		 WHERE a.class_id = $1 AND a.date = $2::date
		 ORDER BY u.full_name`,
		classID, date,
	)
	if err != nil {
		return nil, fmt.Errorf("attendance repo list by class: %w", translateError(err))
	}
	defer rows.Close()

	records := []models.ClassAttendance{}
	for rows.Next() {
		var a models.ClassAttendance
		if err := rows.Scan(&a.ID, &a.Status, &a.StudentID, &a.FullName); err != nil {
			return nil, fmt.Errorf("attendance repo list by class scan: %w", err)
		}
		records = append(records, a)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("attendance repo list by class rows: %w", err)
	}
	return records, nil
}

func (r *AttendanceRepository) ListByStudent(ctx context.Context, studentID int) ([]models.StudentAttendance, error) {
	rows, err := r.db.Query(ctx,
		`SELECT to_char(date, 'YYYY-MM-DD'), status
		 FROM attendance WHERE student_id = $1 ORDER BY date DESC`,
		studentID,
	)
	if err != nil {
		return nil, fmt.Errorf("attendance repo list by student: %w", translateError(err))
	}
	defer rows.Close()

	records := []models.StudentAttendance{}
	for rows.Next() {
		var a models.StudentAttendance
		if err := rows.Scan(&a.Date, &a.Status); err != nil {
			return nil, fmt.Errorf("attendance repo list by student scan: %w", err)
		}
		records = append(records, a)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("attendance repo list by student rows: %w", err)
	}
	return records, nil
}
