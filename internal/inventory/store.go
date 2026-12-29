// Package inventory provides a concurrency-safe store interface and
// in-memory implementation for products and stock reservation (FR-1..FR-4, FR-12).
package inventory

import (
	"fmt"
	"sort"
	"sync"

	"godepo/internal/model"
)

// Store defines the operations required by the CLI and order processor.
type Store interface {
	Load(products []model.Product) error
	Product(id string) (model.Product, bool)
	ListSorted() []model.Product
	CategoryTotals() []model.CategorySummary
	LowStock(threshold int) []model.Product
	Reserve(items []model.OrderItem) (map[string]model.Product, error)
	Release(items []model.OrderItem)
	Snapshot() []model.Product
}

// MemoryStore is a mutex-protected in-memory implementation of Store.
type MemoryStore struct {
	mu       sync.RWMutex
	products map[string]*model.Product
}

// NewMemoryStore creates an empty MemoryStore.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		products: make(map[string]*model.Product),
	}
}

// Load replaces the current inventory with the provided product slice.
func (s *MemoryStore) Load(products []model.Product) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	next := make(map[string]*model.Product, len(products))
	for _, p := range products {
		if p.ID == "" {
			return fmt.Errorf("ürün ID boş olamaz (ürün: %q)", p.Name)
		}
		if p.Price < 0 {
			return fmt.Errorf("ürün fiyatı negatif olamaz (%s: %.2f)", p.ID, p.Price)
		}
		if p.Stock < 0 {
			return fmt.Errorf("ürün stoğu negatif olamaz (%s: %d)", p.ID, p.Stock)
		}
		if _, exists := next[p.ID]; exists {
			return fmt.Errorf("tekrarlayan ürün ID: %s", p.ID)
		}
		copyP := p
		next[p.ID] = &copyP
	}

	s.products = next
	return nil
}

// Product returns a copy of the product with the given ID.
func (s *MemoryStore) Product(id string) (model.Product, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	p, ok := s.products[id]
	if !ok {
		return model.Product{}, false
	}
	return *p, true
}

// ListSorted returns all products sorted by Category ascending, then Name ascending (FR-2).
func (s *MemoryStore) ListSorted() []model.Product {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.sortedCopyLocked()
}

// CategoryTotals computes the total stock value for each category (FR-3).
func (s *MemoryStore) CategoryTotals() []model.CategorySummary {
	s.mu.RLock()
	defer s.mu.RUnlock()

	agg := make(map[string]*model.CategorySummary)
	for _, p := range s.products {
		summary, ok := agg[p.Category]
		if !ok {
			summary = &model.CategorySummary{Category: p.Category}
			agg[p.Category] = summary
		}
		summary.ProductCount++
		summary.TotalUnits += p.Stock
		summary.TotalValue += float64(p.Stock) * p.Price
	}

	result := make([]model.CategorySummary, 0, len(agg))
	for _, summary := range agg {
		result = append(result, *summary)
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].Category < result[j].Category
	})
	return result
}

// LowStock returns products whose stock is strictly below threshold (FR-4).
func (s *MemoryStore) LowStock(threshold int) []model.Product {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var result []model.Product
	for _, p := range s.products {
		if p.Stock < threshold {
			result = append(result, *p)
		}
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].Stock != result[j].Stock {
			return result[i].Stock < result[j].Stock
		}
		return result[i].Name < result[j].Name
	})
	return result
}

// Reserve atomically validates availability and deducts stock for all items (FR-12).
// If any item is missing or lacks stock, no stock is deducted.
func (s *MemoryStore) Reserve(items []model.OrderItem) (map[string]model.Product, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	required := make(map[string]int, len(items))
	for _, item := range items {
		required[item.ProductID] += item.Quantity
	}

	reservedProducts := make(map[string]model.Product, len(required))
	for productID, qty := range required {
		p, ok := s.products[productID]
		if !ok {
			return nil, fmt.Errorf("%w: %s", model.ErrProductNotFound, productID)
		}
		if p.Stock < qty {
			return nil, fmt.Errorf("%w: %s (istenen: %d, mevcut: %d)", model.ErrInsufficientStock, productID, qty, p.Stock)
		}
		reservedProducts[productID] = *p
	}

	for productID, qty := range required {
		s.products[productID].Stock -= qty
	}
	return reservedProducts, nil
}

// Release returns previously reserved stock back to inventory (FR-12).
func (s *MemoryStore) Release(items []model.OrderItem) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, item := range items {
		if p, ok := s.products[item.ProductID]; ok {
			p.Stock += item.Quantity
		}
	}
}

// Snapshot returns a sorted snapshot of the current inventory for reporting (FR-17).
func (s *MemoryStore) Snapshot() []model.Product {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.sortedCopyLocked()
}

func (s *MemoryStore) sortedCopyLocked() []model.Product {
	result := make([]model.Product, 0, len(s.products))
	for _, p := range s.products {
		result = append(result, *p)
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].Category != result[j].Category {
			return result[i].Category < result[j].Category
		}
		return result[i].Name < result[j].Name
	})
	return result
}
