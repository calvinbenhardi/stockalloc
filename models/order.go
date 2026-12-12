package models

import "time"

type Order struct {
	ID        int64     `json:"id"`
	Status    string    `json:"status" db:",default"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	OrderItems []OrderItem `json:"order_items,omitzero" model:"has_many"`
}
