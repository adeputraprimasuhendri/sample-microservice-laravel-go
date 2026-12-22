package models

import (
	"time"

	"go.laravel.com/model"
)

type Product struct {
	model.Model

	ID            int64   `json:"id"`
	MerchantID    int64   `json:"merchant_id"`
	CategoryID    int64   `json:"category_id"`
	Name          string  `json:"name"`
	Slug          string  `json:"slug"`
	Description   *string `json:"description"`
	SKU           string  `json:"sku"`
	StockQuantity int64   `json:"stock_quantity" db:",default"`
	IsActive      bool    `json:"is_active" db:",default"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`

	Category *Category      `json:"category,omitzero" model:"belongs_to"`
	Prices   []ProductPrice `json:"prices,omitzero" model:"has_many"`
	Specs    []ProductSpec  `json:"specs,omitzero" model:"has_many"`
}
