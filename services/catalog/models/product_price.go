package models

import (
	"time"

	"go.laravel.com/model"
	"go.laravel.com/numeric"
)

type ProductPrice struct {
	model.Model

	ID        int64           `json:"id"`
	ProductID int64           `json:"product_id"`
	PriceType string          `json:"price_type"`
	Amount    numeric.Decimal `json:"amount"`
	Currency  string          `json:"currency" db:",default"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`

	Product *Product `json:"product,omitzero" model:"belongs_to"`
}
