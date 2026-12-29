// Package payment defines the Payer interface, shared BasePayer behavior via
// struct embedding, and a thread-safe payment method registry (FR-8, FR-9).
package payment

import (
	"context"
	"math"
	"sync"
	"time"
)

// Payer is implemented by every payment method supported by godepo (FR-8).
type Payer interface {
	Name() string
	Pay(ctx context.Context, amount float64) (fee float64, err error)
}

// Resolver looks up registered payment methods without exposing concrete types.
type Resolver interface {
	Get(method string) (Payer, bool)
}

// BasePayer provides shared fields and behavior meant to be embedded into
// concrete payment method structs (FR-9).
type BasePayer struct {
	methodName      string
	feeRate         float64
	fixedFee        float64
	processingDelay time.Duration
}

// NewBasePayer constructs a reusable BasePayer configuration.
func NewBasePayer(methodName string, feeRate, fixedFee float64, processingDelay time.Duration) BasePayer {
	return BasePayer{
		methodName:      methodName,
		feeRate:         feeRate,
		fixedFee:        fixedFee,
		processingDelay: processingDelay,
	}
}

// Name returns the canonical identifier of the payment method.
func (b BasePayer) Name() string {
	return b.methodName
}

// CalculateFee calculates the commission fee rounded to two decimal places.
func (b BasePayer) CalculateFee(amount float64) float64 {
	raw := amount*b.feeRate + b.fixedFee
	return math.Round(raw*100) / 100
}

// Wait simulates payment gateway latency while respecting context cancellation.
func (b BasePayer) Wait(ctx context.Context) error {
	if b.processingDelay <= 0 {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
			return nil
		}
	}

	timer := time.NewTimer(b.processingDelay)
	defer timer.Stop()

	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Registry maps payment method names to Payer implementations.
type Registry struct {
	mu     sync.RWMutex
	payers map[string]Payer
}

// NewRegistry creates an empty payment Registry.
func NewRegistry() *Registry {
	return &Registry{
		payers: make(map[string]Payer),
	}
}

// Register adds or replaces a payment method in the registry.
func (r *Registry) Register(p Payer) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.payers[p.Name()] = p
}

// Get retrieves the Payer registered under the given method name.
func (r *Registry) Get(method string) (Payer, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	p, ok := r.payers[method]
	return p, ok
}
