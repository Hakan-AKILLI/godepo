package model

import "time"

// SummaryReport summarizes an order processing batch (FR-17).
type SummaryReport struct {
	GeneratedAt     time.Time          `json:"generated_at"`
	TotalOrders     int                `json:"total_orders"`
	CompletedOrders int                `json:"completed_orders"`
	FailedOrders    int                `json:"failed_orders"`
	TimedOutOrders  int                `json:"timed_out_orders"`
	Interrupted     bool               `json:"interrupted"`
	TotalRevenue    float64            `json:"total_revenue"`
	TotalFees       float64            `json:"total_fees"`
	CategoryRevenue map[string]float64 `json:"category_revenue"`
	FailureReasons  map[string]int     `json:"failure_reasons"`
	Results         []OrderResult      `json:"results"`
}
