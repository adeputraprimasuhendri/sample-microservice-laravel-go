package models

import (
	"time"

	"go.laravel.com/model"
)

type SpecType struct {
	model.Model

	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	DataType  string    `json:"data_type" db:",default"`
	Unit      *string   `json:"unit"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
