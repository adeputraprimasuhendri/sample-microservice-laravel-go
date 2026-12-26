package models

import (
	"time"

	"go.laravel.com/model"
)

type MediaFile struct {
	model.Model

	ID           int64     `json:"id"`
	Disk         string    `json:"disk"`
	Bucket       string    `json:"bucket"`
	Path         string    `json:"path"`
	Filename     string    `json:"filename"`
	OriginalName string    `json:"original_name"`
	MimeType     string    `json:"mime_type"`
	Size         int64     `json:"size"`
	EntityType   *string   `json:"entity_type"`
	EntityID     *int64    `json:"entity_id"`
	SortOrder    int64     `json:"sort_order" db:",default"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}
