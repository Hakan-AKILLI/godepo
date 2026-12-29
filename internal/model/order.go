package model

import "time"

// MaxOrderItems is the maximum number of distinct products allowed per order (FR-7).
const MaxOrderItems = 10

// OrderStatus represents the terminal outcome of processing an order.
type OrderStatus string

const (
	StatusCompleted OrderStatus = "completed"
	StatusFailed    OrderStatus = "failed"
	StatusTimedOut  OrderStatus = "timed_out"
)

// AllStatuses enumerates every valid order status using a fixed-size array.
var AllStatuses = [3]OrderStatus{
	StatusCompleted,
	StatusFailed,
	StatusTimedOut,
}

// OrderItem represents a product and requested quantity inside an order.
type OrderItem struct {
	ProductID string `json:"product_id"`
	Quantity  int    `json:"quantity"`
}

// Order represents a customer order loaded from JSON (FR-5).
type Order struct {
	ID              string      `json:"id"`
	Customer        string      `json:"customer"`
	PaymentMethod   string      `json:"payment_method"`
	Items           []OrderItem `json:"items"`
	SimulateDelayMs int         `json:"simulate_delay_ms,omitempty"`
	SimulatePanic   bool        `json:"simulate_panic,omitempty"`
}

// OrderResult captures the outcome of processing a single order.
type OrderResult struct {
	OrderID         string             `json:"order_id"`
	Customer        string             `json:"customer"`
	PaymentMethod   string             `json:"payment_method"`
	Status          OrderStatus        `json:"status"`
	Subtotal        float64            `json:"subtotal"`
	Fee             float64            `json:"fee"`
	Total           float64            `json:"total"`
	CategoryRevenue map[string]float64 `json:"category_revenue,omitempty"`
	ErrorReason     string             `json:"error_reason,omitempty"`
	DurationMs      int64              `json:"duration_ms"`
	Timestamp       time.Time          `json:"timestamp"`
}
