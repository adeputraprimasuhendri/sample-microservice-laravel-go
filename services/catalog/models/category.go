package models

import (
	"time"

	"go.laravel.com/model"
)

type Category struct {
	model.Model

	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Slug      string    `json:"slug"`
	ParentID  *int64    `json:"parent_id"`
	SortOrder int64     `json:"sort_order" db:",default"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Parent   *Category  `json:"parent,omitzero" model:"belongs_to"`
	Children []Category `json:"children,omitzero" model:"has_many,foreign_key=parent_id"`
	Products []Product  `json:"products,omitzero" model:"has_many"`
}
