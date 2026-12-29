package payment

import (
	"context"
	"fmt"
	"time"
)

// CreditCard processes card payments using embedded BasePayer behavior (FR-8, FR-9).
type CreditCard struct {
	BasePayer
}

// NewCreditCard returns a CreditCard payer with a 2% commission fee.
func NewCreditCard() *CreditCard {
	return &CreditCard{
		BasePayer: NewBasePayer("credit_card", 0.02, 0.0, 25*time.Millisecond),
	}
}

// Pay simulates charging a credit card and returns the calculated fee.
func (c *CreditCard) Pay(ctx context.Context, amount float64) (float64, error) {
	if amount < 0 {
		return 0, fmt.Errorf("geçersiz ödeme tutarı: %.2f", amount)
	}
	if err := c.Wait(ctx); err != nil {
		return 0, err
	}
	return c.CalculateFee(amount), nil
}
