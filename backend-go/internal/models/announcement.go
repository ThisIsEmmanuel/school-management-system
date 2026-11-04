package models

import "time"

// Announcement is a notice posted by the administrator.
type Announcement struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
	PostedBy  *string   `json:"posted_by"`
}
