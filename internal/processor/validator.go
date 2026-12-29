// Package processor validates and concurrently processes customer orders
// using worker goroutines, buffered channels, timeouts, and panic recovery.
package processor

import (
	"fmt"

	"godepo/internal/inventory"
	"godepo/internal/model"
	"godepo/internal/payment"
)

// ValidateOrder checks all business rules for an order before stock reservation (FR-6, FR-7).
func ValidateOrder(order model.Order, store inventory.Store, resolver payment.Resolver) (payment.Payer, error) {
	if len(order.Items) == 0 {
		return nil, model.ErrEmptyOrder
	}

	distinctProducts := make(map[string]struct{}, len(order.Items))
	for _, item := range order.Items {
		if item.Quantity <= 0 {
			return nil, fmt.Errorf("%w (ürün: %s, adet: %d)", model.ErrInvalidQuantity, item.ProductID, item.Quantity)
		}
		distinctProducts[item.ProductID] = struct{}{}
	}

	if len(distinctProducts) > model.MaxOrderItems {
		return nil, fmt.Errorf("%w (bulunan: %d)", model.ErrTooManyItems, len(distinctProducts))
	}

	for productID := range distinctProducts {
		if _, ok := store.Product(productID); !ok {
			return nil, fmt.Errorf("%w: %s", model.ErrProductNotFound, productID)
		}
	}

	payer, ok := resolver.Get(order.PaymentMethod)
	if !ok {
		return nil, fmt.Errorf("%w: %s", model.ErrUnknownPaymentMethod, order.PaymentMethod)
	}

	return payer, nil
}
