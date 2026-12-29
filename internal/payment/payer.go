package payment

import (
	"context"
	"math"
	"sync"
	"time"
)

type Payer interface {
	Name() string
	Pay(ctx context.Context, amount float64) (fee float64, err error)
}

type Resolver interface {
	Get(method string) (Payer, bool)
}

type BasePayer struct {
	methodName      string
	feeRate         float64
	fixedFee        float64
	processingDelay time.Duration
}

func NewBasePayer(methodName string, feeRate, fixedFee float64, processingDelay time.Duration) BasePayer {
	return BasePayer{
		methodName:      methodName,
		feeRate:         feeRate,
		fixedFee:        fixedFee,
		processingDelay: processingDelay,
	}
}

func (b BasePayer) Name() string {
	return b.methodName
}

func (b BasePayer) CalculateFee(amount float64) float64 {
	raw := amount*b.feeRate + b.fixedFee
	return math.Round(raw*100) / 100
}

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

type Registry struct {
	mu     sync.RWMutex
	payers map[string]Payer
}

func NewRegistry() *Registry {
	return &Registry{
		payers: make(map[string]Payer),
	}
}

func (r *Registry) Register(p Payer) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.payers[p.Name()] = p
}

func (r *Registry) Get(method string) (Payer, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	p, ok := r.payers[method]
	return p, ok
}
