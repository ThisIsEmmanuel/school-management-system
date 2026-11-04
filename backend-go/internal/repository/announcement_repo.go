package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ThisIsEmmanuel/school-management-system/backend-go/internal/models"
)

type AnnouncementRepository struct {
	db *pgxpool.Pool
}

func NewAnnouncementRepository(db *pgxpool.Pool) *AnnouncementRepository {
	return &AnnouncementRepository{db: db}
}

// List returns announcements, newest first.
func (r *AnnouncementRepository) List(ctx context.Context) ([]models.Announcement, error) {
	rows, err := r.db.Query(ctx,
		`SELECT a.id, a.title, a.body, a.created_at, u.full_name
		 FROM announcements a
		 LEFT JOIN users u ON a.posted_by = u.id
		 ORDER BY a.created_at DESC`)
	if err != nil {
		return nil, fmt.Errorf("announcement repo list: %w", translateError(err))
	}
	defer rows.Close()

	announcements := []models.Announcement{}
	for rows.Next() {
		var a models.Announcement
		if err := rows.Scan(&a.ID, &a.Title, &a.Body, &a.CreatedAt, &a.PostedBy); err != nil {
			return nil, fmt.Errorf("announcement repo list scan: %w", err)
		}
		announcements = append(announcements, a)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("announcement repo list rows: %w", err)
	}
	return announcements, nil
}

func (r *AnnouncementRepository) Create(ctx context.Context, title, body string, postedBy int) (int, error) {
	var id int
	err := r.db.QueryRow(ctx,
		`INSERT INTO announcements (title, body, posted_by) VALUES ($1, $2, $3) RETURNING id`,
		title, body, postedBy,
	).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("announcement repo create: %w", translateError(err))
	}
	return id, nil
}
