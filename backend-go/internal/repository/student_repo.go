package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ThisIsEmmanuel/school-management-system/backend-go/internal/models"
	"github.com/ThisIsEmmanuel/school-management-system/backend-go/internal/utils"
)

type StudentRepository struct {
	db *pgxpool.Pool
}

func NewStudentRepository(db *pgxpool.Pool) *StudentRepository {
	return &StudentRepository{db: db}
}

// Dates are returned as text (YYYY-MM-DD) so they are easy to send as JSON.
const studentSelect = `
	SELECT s.id, s.user_id, s.admission_no, to_char(s.date_of_birth, 'YYYY-MM-DD'),
	       s.photo_url, s.guardian_name, s.guardian_phone,
	       u.full_name, u.email, c.name, s.class_id
	FROM students s
	JOIN users u ON s.user_id = u.id
	LEFT JOIN classes c ON s.class_id = c.id`

// scanStudent reads one row of studentSelect.
func scanStudent(row pgx.Row, s *models.Student) error {
	return row.Scan(
		&s.ID, &s.UserID, &s.AdmissionNo, &s.DateOfBirth,
		&s.PhotoURL, &s.GuardianName, &s.GuardianPhone,
		&s.FullName, &s.Email, &s.ClassName, &s.ClassID,
	)
}

func (r *StudentRepository) List(ctx context.Context) ([]models.Student, error) {
	rows, err := r.db.Query(ctx, studentSelect+` ORDER BY u.full_name`)
	if err != nil {
		return nil, fmt.Errorf("student repo list: %w", translateError(err))
	}
	defer rows.Close()

	students := []models.Student{}
	for rows.Next() {
		var s models.Student
		if err := scanStudent(rows, &s); err != nil {
			return nil, fmt.Errorf("student repo list scan: %w", err)
		}
		students = append(students, s)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("student repo list rows: %w", err)
	}
	return students, nil
}

func (r *StudentRepository) GetByID(ctx context.Context, id int) (*models.Student, error) {
	var s models.Student
	err := scanStudent(r.db.QueryRow(ctx, studentSelect+` WHERE s.id = $1`, id), &s)
	if err != nil {
		return nil, fmt.Errorf("student repo get by id: %w", translateError(err))
	}
	return &s, nil
}

func (r *StudentRepository) GetByUserID(ctx context.Context, userID int) (*models.Student, error) {
	var s models.Student
	err := scanStudent(r.db.QueryRow(ctx, studentSelect+` WHERE s.user_id = $1`, userID), &s)
	if err != nil {
		return nil, fmt.Errorf("student repo get by user id: %w", translateError(err))
	}
	return &s, nil
}

// OwnerUserID returns the login account that belongs to a student record.
func (r *StudentRepository) OwnerUserID(ctx context.Context, studentID int) (int, error) {
	var userID int
	err := r.db.QueryRow(ctx, `SELECT user_id FROM students WHERE id = $1`, studentID).Scan(&userID)
	if err != nil {
		return 0, fmt.Errorf("student repo owner: %w", translateError(err))
	}
	return userID, nil
}

// Create enrols a student. Blank text values are stored as NULL.
func (r *StudentRepository) Create(ctx context.Context, in models.CreateStudentInput) (int, error) {
	var id int
	err := r.db.QueryRow(ctx,
		`INSERT INTO students (user_id, class_id, admission_no, date_of_birth, guardian_name, guardian_phone, photo_url)
		 VALUES ($1, $2, $3, NULLIF($4::text, '')::date, NULLIF($5::text, ''), NULLIF($6::text, ''), NULLIF($7::text, ''))
		 RETURNING id`,
		in.UserID, in.ClassID, in.AdmissionNo, in.DateOfBirth, in.GuardianName, in.GuardianPhone, in.PhotoURL,
	).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("student repo create: %w", translateError(err))
	}
	return id, nil
}

func (r *StudentRepository) Update(ctx context.Context, id int, in models.UpdateStudentInput) error {
	result, err := r.db.Exec(ctx,
		`UPDATE students
		 SET class_id = $1,
		     guardian_name = NULLIF($2::text, ''),
		     guardian_phone = NULLIF($3::text, ''),
		     photo_url = NULLIF($4::text, '')
		 WHERE id = $5`,
		in.ClassID, in.GuardianName, in.GuardianPhone, in.PhotoURL, id,
	)
	if err != nil {
		return fmt.Errorf("student repo update: %w", translateError(err))
	}
	if result.RowsAffected() == 0 {
		return utils.ErrNotFound
	}
	return nil
}

func (r *StudentRepository) Delete(ctx context.Context, id int) error {
	result, err := r.db.Exec(ctx, `DELETE FROM students WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("student repo delete: %w", translateError(err))
	}
	if result.RowsAffected() == 0 {
		return utils.ErrNotFound
	}
	return nil
}
