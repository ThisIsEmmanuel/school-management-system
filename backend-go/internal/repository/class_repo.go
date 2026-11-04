package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ThisIsEmmanuel/school-management-system/backend-go/internal/models"
	"github.com/ThisIsEmmanuel/school-management-system/backend-go/internal/utils"
)

type ClassRepository struct {
	db *pgxpool.Pool
}

func NewClassRepository(db *pgxpool.Pool) *ClassRepository {
	return &ClassRepository{db: db}
}

func (r *ClassRepository) List(ctx context.Context) ([]models.Class, error) {
	rows, err := r.db.Query(ctx,
		`SELECT c.id, c.name, u.full_name
		 FROM classes c
		 LEFT JOIN users u ON c.teacher_id = u.id
		 ORDER BY c.name`)
	if err != nil {
		return nil, fmt.Errorf("class repo list: %w", translateError(err))
	}
	defer rows.Close()

	classes := []models.Class{}
	for rows.Next() {
		var c models.Class
		if err := rows.Scan(&c.ID, &c.Name, &c.TeacherName); err != nil {
			return nil, fmt.Errorf("class repo list scan: %w", err)
		}
		classes = append(classes, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("class repo list rows: %w", err)
	}
	return classes, nil
}

func (r *ClassRepository) Create(ctx context.Context, name string, teacherID *int) (int, error) {
	var id int
	err := r.db.QueryRow(ctx,
		`INSERT INTO classes (name, teacher_id) VALUES ($1, $2) RETURNING id`,
		name, teacherID,
	).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("class repo create: %w", translateError(err))
	}
	return id, nil
}

func (r *ClassRepository) Delete(ctx context.Context, id int) error {
	result, err := r.db.Exec(ctx, `DELETE FROM classes WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("class repo delete: %w", translateError(err))
	}
	if result.RowsAffected() == 0 {
		return utils.ErrNotFound
	}
	return nil
}

func (r *ClassRepository) ListSubjects(ctx context.Context, classID int) ([]models.Subject, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, name FROM subjects WHERE class_id = $1 ORDER BY name`, classID)
	if err != nil {
		return nil, fmt.Errorf("class repo list subjects: %w", translateError(err))
	}
	defer rows.Close()

	subjects := []models.Subject{}
	for rows.Next() {
		var s models.Subject
		if err := rows.Scan(&s.ID, &s.Name); err != nil {
			return nil, fmt.Errorf("class repo list subjects scan: %w", err)
		}
		subjects = append(subjects, s)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("class repo list subjects rows: %w", err)
	}
	return subjects, nil
}

func (r *ClassRepository) CreateSubject(ctx context.Context, classID int, name string) (int, error) {
	var id int
	err := r.db.QueryRow(ctx,
		`INSERT INTO subjects (name, class_id) VALUES ($1, $2) RETURNING id`,
		name, classID,
	).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("class repo create subject: %w", translateError(err))
	}
	return id, nil
}
