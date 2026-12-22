package models

import (
	"time"

	"go.laravel.com/model"
)

type MerchantProfile struct {
	model.Model

	ID          int64     `json:"id"`
	StoreName   string    `json:"store_name"`
	Description *string   `json:"description"`
	Phone       *string   `json:"phone"`
	Address     *string   `json:"address"`
	City        *string   `json:"city"`
	Province    *string   `json:"province"`
	PostalCode  *string   `json:"postal_code"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
