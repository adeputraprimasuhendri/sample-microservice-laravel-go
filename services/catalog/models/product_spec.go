package models

import (
	"time"

	"go.laravel.com/model"
)

type ProductSpec struct {
	model.Model

	ID         int64     `json:"id"`
	ProductID  int64     `json:"product_id"`
	SpecTypeID int64     `json:"spec_type_id"`
	Value      string    `json:"value"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`

	Product  *Product  `json:"product,omitzero" model:"belongs_to"`
	SpecType *SpecType `json:"spec_type,omitzero" model:"belongs_to"`
}
