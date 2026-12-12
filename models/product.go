package models

import "time"

type Product struct {
	ID               int64     `json:"id"`
	SKU              string    `json:"sku"`
	Name             string    `json:"name"`
	StockOnHand      int64     `json:"stock_on_hand"`
	ReorderThreshold int64     `json:"reorder_threshold"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}
