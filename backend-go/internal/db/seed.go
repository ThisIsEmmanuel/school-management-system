package db

import (
	"context"
	"errors"
	"fmt"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ThisIsEmmanuel/school-management-system/backend-go/internal/config"
	"github.com/ThisIsEmmanuel/school-management-system/backend-go/internal/utils"
)

// RunSeed creates the first administrator account.
// If an account with the same email already exists, nothing changes.
func RunSeed(ctx context.Context, pool *pgxpool.Pool, admin config.AdminConfig) error {
	if admin.Name == "" || admin.Email == "" || admin.Password == "" {
		return errors.New("ADMIN_NAME, ADMIN_EMAIL and ADMIN_PASSWORD must all be set")
	}

	hash, err := utils.HashPassword(admin.Password)
	if err != nil {
		return fmt.Errorf("hash admin password: %w", err)
	}

	result, err := pool.Exec(ctx,
		`INSERT INTO users (full_name, email, password_hash, role)
		 VALUES ($1, $2, $3, 'admin')
		 ON CONFLICT (email) DO NOTHING`,
		admin.Name, admin.Email, hash,
	)
	if err != nil {
		return fmt.Errorf("insert admin: %w", err)
	}

	if result.RowsAffected() == 0 {
		log.Printf("admin %s already exists, seed skipped", admin.Email)
		return nil
	}

	log.Printf("admin %s created. Change the password after the first login.", admin.Email)
	return nil
}
