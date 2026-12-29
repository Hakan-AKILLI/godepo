// Package storage handles JSON persistence and order logging (FR-1, FR-5, FR-17, FR-18).
package storage

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"godepo/internal/model"
)

// LoadProducts reads and decodes the products JSON file (FR-1).
func LoadProducts(path string) ([]model.Product, error) {
	var products []model.Product
	if err := loadJSON(path, &products); err != nil {
		return nil, fmt.Errorf("ürün dosyası okunamadı (%s): %w", path, err)
	}
	return products, nil
}

// LoadOrders reads and decodes the orders JSON file (FR-5).
func LoadOrders(path string) ([]model.Order, error) {
	var orders []model.Order
	if err := loadJSON(path, &orders); err != nil {
		return nil, fmt.Errorf("sipariş dosyası okunamadı (%s): %w", path, err)
	}
	return orders, nil
}

// SaveJSON writes data as indented JSON into dir/filename, creating dir if needed (FR-17).
func SaveJSON(dir, filename string, data any) (string, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("çıktı dizini oluşturulamadı (%s): %w", dir, err)
	}

	payload, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return "", fmt.Errorf("JSON verisi serileştirilemedi (%s): %w", filename, err)
	}
	payload = append(payload, '\n')

	fullPath := filepath.Join(dir, filename)
	if err := os.WriteFile(fullPath, payload, 0o644); err != nil {
		return "", fmt.Errorf("dosya yazılamadı (%s): %w", fullPath, err)
	}
	return fullPath, nil
}

func loadJSON(path string, target any) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("dosya bulunamadı: %w", err)
		}
		return err
	}

	if err := json.Unmarshal(raw, target); err != nil {
		return fmt.Errorf("geçersiz JSON formatı: %w", err)
	}
	return nil
}
