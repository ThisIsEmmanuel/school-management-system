package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ThisIsEmmanuel/school-management-system/backend-go/internal/models"
)

type TimetableRepository struct {
	db *pgxpool.Pool
}

func NewTimetableRepository(db *pgxpool.Pool) *TimetableRepository {
	return &TimetableRepository{db: db}
}

// ListByClass returns the periods of a class in week order. Times are returned as HH:MM.
func (r *TimetableRepository) ListByClass(ctx context.Context, classID int) ([]models.TimetableEntry, error) {
	rows, err := r.db.Query(ctx,
		`SELECT t.id, t.day_of_week, to_char(t.start_time, 'HH24:MI'), to_char(t.end_time, 'HH24:MI'), sub.name
		 FROM timetable t
		 JOIN subjects sub ON t.subject_id = sub.id
		 WHERE t.class_id = $1
		 ORDER BY
		   array_position(ARRAY['Monday','Tuesday','Wednesday','Thursday','Friday'], t.day_of_week::text),
		   t.start_time`,
		classID,
	)
	if err != nil {
		return nil, fmt.Errorf("timetable repo list by class: %w", translateError(err))
	}
	defer rows.Close()

	entries := []models.TimetableEntry{}
	for rows.Next() {
		var e models.TimetableEntry
		if err := rows.Scan(&e.ID, &e.DayOfWeek, &e.StartTime, &e.EndTime, &e.SubjectName); err != nil {
			return nil, fmt.Errorf("timetable repo list by class scan: %w", err)
		}
		entries = append(entries, e)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("timetable repo list by class rows: %w", err)
	}
	return entries, nil
}

func (r *TimetableRepository) Create(ctx context.Context, in models.AddTimetableInput) (int, error) {
	var id int
	err := r.db.QueryRow(ctx,
		`INSERT INTO timetable (class_id, subject_id, day_of_week, start_time, end_time)
		 VALUES ($1, $2, $3, $4::time, $5::time)
		 RETURNING id`,
		in.ClassID, in.SubjectID, in.DayOfWeek, in.StartTime, in.EndTime,
	).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("timetable repo create: %w", translateError(err))
	}
	return id, nil
}
