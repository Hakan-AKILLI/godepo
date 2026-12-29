// Package config loads runtime configuration from environment variables
// with sensible defaults (FR-16).
package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	defaultWorkers           = 4
	defaultQueueSize         = 16
	defaultTimeoutMs         = 500
	defaultProductsFile      = "data/products.json"
	defaultOrdersFile        = "data/orders.json"
	defaultOutputDir         = "output"
	defaultLogFile           = "output/orders.log"
	defaultLowStockThreshold = 5
	defaultWalletBalance     = 5000.0
)

// Config holds all configurable parameters for godepo.
type Config struct {
	Workers           int
	QueueSize         int
	Timeout           time.Duration
	ProductsFile      string
	OrdersFile        string
	OutputDir         string
	LogFile           string
	LowStockThreshold int
	WalletBalance     float64
}

// Load reads environment variables and returns a validated Config.
func Load() (Config, error) {
	workers, err := getPositiveIntEnv("GODEPO_WORKERS", defaultWorkers, false)
	if err != nil {
		return Config{}, err
	}

	queueSize, err := getPositiveIntEnv("GODEPO_QUEUE_SIZE", defaultQueueSize, false)
	if err != nil {
		return Config{}, err
	}

	timeoutMs, err := getPositiveIntEnv("GODEPO_TIMEOUT_MS", defaultTimeoutMs, false)
	if err != nil {
		return Config{}, err
	}

	lowStock, err := getPositiveIntEnv("GODEPO_LOW_STOCK", defaultLowStockThreshold, true)
	if err != nil {
		return Config{}, err
	}

	walletBalance, err := getNonNegativeFloatEnv("GODEPO_WALLET_BALANCE", defaultWalletBalance)
	if err != nil {
		return Config{}, err
	}

	return Config{
		Workers:           workers,
		QueueSize:         queueSize,
		Timeout:           time.Duration(timeoutMs) * time.Millisecond,
		ProductsFile:      getStringEnv("GODEPO_PRODUCTS_FILE", defaultProductsFile),
		OrdersFile:        getStringEnv("GODEPO_ORDERS_FILE", defaultOrdersFile),
		OutputDir:         getStringEnv("GODEPO_OUTPUT_DIR", defaultOutputDir),
		LogFile:           getStringEnv("GODEPO_LOG_FILE", defaultLogFile),
		LowStockThreshold: lowStock,
		WalletBalance:     walletBalance,
	}, nil
}

func getStringEnv(key, fallback string) string {
	val, ok := os.LookupEnv(key)
	if !ok {
		return fallback
	}
	trimmed := strings.TrimSpace(val)
	if trimmed == "" {
		return fallback
	}
	return trimmed
}

func getPositiveIntEnv(key string, fallback int, allowZero bool) (int, error) {
	val, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(val) == "" {
		return fallback, nil
	}
	n, err := strconv.Atoi(strings.TrimSpace(val))
	if err != nil {
		return 0, fmt.Errorf("geçersiz ortam değişkeni %s=%q: tam sayı bekleniyor: %w", key, val, err)
	}
	if allowZero {
		if n < 0 {
			return 0, fmt.Errorf("geçersiz ortam değişkeni %s=%d: 0 veya daha büyük olmalı", key, n)
		}
		return n, nil
	}
	if n <= 0 {
		return 0, fmt.Errorf("geçersiz ortam değişkeni %s=%d: 0'dan büyük olmalı", key, n)
	}
	return n, nil
}

func getNonNegativeFloatEnv(key string, fallback float64) (float64, error) {
	val, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(val) == "" {
		return fallback, nil
	}
	f, err := strconv.ParseFloat(strings.TrimSpace(val), 64)
	if err != nil {
		return 0, fmt.Errorf("geçersiz ortam değişkeni %s=%q: sayısal değer bekleniyor: %w", key, val, err)
	}
	if f < 0 {
		return 0, fmt.Errorf("geçersiz ortam değişkeni %s=%.2f: negatif olamaz", key, f)
	}
	return f, nil
}
