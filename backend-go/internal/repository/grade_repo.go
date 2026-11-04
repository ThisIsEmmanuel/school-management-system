package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ThisIsEmmanuel/school-management-system/backend-go/internal/models"
)

type GradeRepository struct {
	db *pgxpool.Pool
}

func NewGradeRepository(db *pgxpool.Pool) *GradeRepository {
	return &GradeRepository{db: db}
}

func (r *GradeRepository) Create(ctx context.Context, in models.AddGradeInput) error {
	_, err := r.db.Exec(ctx,
		`INSERT INTO grades (student_id, subject_id, term, score, remark)
		 VALUES ($1, $2, $3, $4, NULLIF($5::text, ''))`,
		in.StudentID, in.SubjectID, in.Term, in.Score, in.Remark,
	)
	if err != nil {
		return fmt.Errorf("grade repo create: %w", translateError(err))
	}
	return nil
}

// ListByStudent returns a student's grades. When term is not empty, only that term is returned.
func (r *GradeRepository) ListByStudent(ctx context.Context, studentID int, term string) ([]models.Grade, error) {
	rows, err := r.db.Query(ctx,
		`SELECT g.id, g.score, g.remark, g.term, sub.name
		 FROM grades g
		 JOIN subjects sub ON g.subject_id = sub.id
		 WHERE g.student_id = $1 AND ($2::text = '' OR g.term = $2::text)
		 ORDER BY sub.name`,
		studentID, term,
	)
	if err != nil {
		return nil, fmt.Errorf("grade repo list by student: %w", translateError(err))
	}
	defer rows.Close()

	grades := []models.Grade{}
	for rows.Next() {
		var g models.Grade
		if err := rows.Scan(&g.ID, &g.Score, &g.Remark, &g.Term, &g.SubjectName); err != nil {
			return nil, fmt.Errorf("grade repo list by student scan: %w", err)
		}
		grades = append(grades, g)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("grade repo list by student rows: %w", err)
	}
	return grades, nil
}
