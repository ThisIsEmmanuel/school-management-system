package db

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// RunMigration creates the tables from the schema file.
// The file only uses IF NOT EXISTS, so running it again is safe.
func RunMigration(ctx context.Context, pool *pgxpool.Pool, path string) error {
	script, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read schema file %s: %w", path, err)
	}

	err = WithTransaction(ctx, pool, func(tx pgx.Tx) error {
		_, execErr := tx.Exec(ctx, string(script))
		return execErr
	})
	if err != nil {
		return fmt.Errorf("run schema: %w", err)
	}

	log.Println("database migration finished")
	return nil
}
