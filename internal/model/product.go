package model

// Product represents an item in the store inventory (FR-1).
type Product struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	Category string  `json:"category"`
	Price    float64 `json:"price"`
	Stock    int     `json:"stock"`
}

// CategorySummary aggregates inventory metrics for a single category (FR-3).
type CategorySummary struct {
	Category     string  `json:"category"`
	ProductCount int     `json:"product_count"`
	TotalUnits   int     `json:"total_units"`
	TotalValue   float64 `json:"total_value"`
}
