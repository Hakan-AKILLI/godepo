package payment

import (
	"context"
	"fmt"
	"sync"
	"time"

	"godepo/internal/model"
)

type Wallet struct {
	BasePayer
	mu      sync.Mutex
	balance float64
}

func NewWallet(initialBalance float64) *Wallet {
	return &Wallet{
		BasePayer: NewBasePayer("wallet", 0.005, 0.0, 15*time.Millisecond),
		balance:   initialBalance,
	}
}

func (w *Wallet) Balance() float64 {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.balance
}

func (w *Wallet) Pay(ctx context.Context, amount float64) (float64, error) {
	if amount < 0 {
		return 0, fmt.Errorf("geçersiz ödeme tutarı: %.2f", amount)
	}
	if err := w.Wait(ctx); err != nil {
		return 0, err
	}

	fee := w.CalculateFee(amount)
	total := amount + fee

	w.mu.Lock()
	defer w.mu.Unlock()

	if w.balance < total {
		return 0, fmt.Errorf("%w: %w (gerekli: %.2f TL, bakiye: %.2f TL)",
			model.ErrPaymentFailed, model.ErrInsufficientBalance, total, w.balance)
	}
	w.balance -= total
	return fee, nil
}
