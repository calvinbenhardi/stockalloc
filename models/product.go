package models

import "time"

type Product struct {
	ID               int64     `json:"id"`
	SKU              string    `json:"sku"`
	Name             string    `json:"name"`
	StockOnHand      int64     `json:"stock_on_hand" db:",default"`
	ReorderThreshold int64     `json:"reorder_threshold" db:",default"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}
