package payment

import (
	"context"
	"fmt"
	"time"
)

// BankTransfer processes wire transfers using embedded BasePayer behavior (FR-8, FR-9).
type BankTransfer struct {
	BasePayer
}

// NewBankTransfer returns a BankTransfer payer with a fixed 5.00 TL fee.
func NewBankTransfer() *BankTransfer {
	return &BankTransfer{
		BasePayer: NewBasePayer("bank_transfer", 0.0, 5.0, 60*time.Millisecond),
	}
}

// Pay simulates completing a bank transfer and returns the fixed fee.
func (b *BankTransfer) Pay(ctx context.Context, amount float64) (float64, error) {
	if amount < 0 {
		return 0, fmt.Errorf("geçersiz ödeme tutarı: %.2f", amount)
	}
	if err := b.Wait(ctx); err != nil {
		return 0, err
	}
	return b.CalculateFee(amount), nil
}
