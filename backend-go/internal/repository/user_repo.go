package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ThisIsEmmanuel/school-management-system/backend-go/internal/models"
	"github.com/ThisIsEmmanuel/school-management-system/backend-go/internal/utils"
)

type UserRepository struct {
	db *pgxpool.Pool
}

func NewUserRepository(db *pgxpool.Pool) *UserRepository {
	return &UserRepository{db: db}
}

// GetByEmail finds a user by email, ignoring upper and lower case.
func (r *UserRepository) GetByEmail(ctx context.Context, email string) (*models.User, error) {
	var u models.User
	err := r.db.QueryRow(ctx,
		`SELECT id, full_name, email, role, password_hash
		 FROM users WHERE LOWER(email) = LOWER($1)`, email,
	).Scan(&u.ID, &u.FullName, &u.Email, &u.Role, &u.PasswordHash)
	if err != nil {
		return nil, fmt.Errorf("user repo get by email: %w", translateError(err))
	}
	return &u, nil
}

func (r *UserRepository) GetByID(ctx context.Context, id int) (*models.User, error) {
	var u models.User
	err := r.db.QueryRow(ctx,
		`SELECT id, full_name, email, role, password_hash
		 FROM users WHERE id = $1`, id,
	).Scan(&u.ID, &u.FullName, &u.Email, &u.Role, &u.PasswordHash)
	if err != nil {
		return nil, fmt.Errorf("user repo get by id: %w", translateError(err))
	}
	return &u, nil
}

// Create adds a user. It returns utils.ErrConflict when the email is already used.
func (r *UserRepository) Create(ctx context.Context, fullName, email, passwordHash, role string) (*models.User, error) {
	var u models.User
	err := r.db.QueryRow(ctx,
		`INSERT INTO users (full_name, email, password_hash, role)
		 VALUES ($1, $2, $3, $4)
		 RETURNING id, full_name, email, role`,
		fullName, email, passwordHash, role,
	).Scan(&u.ID, &u.FullName, &u.Email, &u.Role)
	if err != nil {
		return nil, fmt.Errorf("user repo create: %w", translateError(err))
	}
	return &u, nil
}

func (r *UserRepository) UpdatePassword(ctx context.Context, id int, passwordHash string) error {
	result, err := r.db.Exec(ctx,
		`UPDATE users SET password_hash = $1 WHERE id = $2`, passwordHash, id)
	if err != nil {
		return fmt.Errorf("user repo update password: %w", translateError(err))
	}
	if result.RowsAffected() == 0 {
		return utils.ErrNotFound
	}
	return nil
}
