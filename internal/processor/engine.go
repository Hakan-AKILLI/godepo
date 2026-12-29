package processor

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sync"
	"time"

	"godepo/internal/inventory"
	"godepo/internal/model"
	"godepo/internal/payment"
	"godepo/internal/storage"
)

// Engine executes orders concurrently using interfaces only (FR-8, FR-11..FR-15).
type Engine struct {
	store     inventory.Store
	resolver  payment.Resolver
	logger    storage.OrderLogger
	workers   int
	queueSize int
	timeout   time.Duration
}

// NewEngine creates a new order processing Engine.
func NewEngine(
	store inventory.Store,
	resolver payment.Resolver,
	logger storage.OrderLogger,
	workers int,
	queueSize int,
	timeout time.Duration,
) *Engine {
	return &Engine{
		store:     store,
		resolver:  resolver,
		logger:    logger,
		workers:   workers,
		queueSize: queueSize,
		timeout:   timeout,
	}
}

// ProcessOrders dispatches orders through a buffered channel to N workers and
// collects all results into a SummaryReport (FR-11, FR-14, FR-17, FR-18).
// When sigCtx is cancelled (e.g. Ctrl+C), new orders stop being enqueued while
// in-flight orders finish normally.
func (e *Engine) ProcessOrders(sigCtx context.Context, orders []model.Order) (model.SummaryReport, error) {
	jobs := make(chan model.Order, e.queueSize)
	results := make(chan model.OrderResult, e.queueSize)

	var wg sync.WaitGroup
	for i := 0; i < e.workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for order := range jobs {
				results <- e.processSingle(order)
			}
		}()
	}

	var (
		interruptedMu sync.Mutex
		interrupted   bool
	)

	go func() {
		defer close(jobs)
		for _, order := range orders {
			select {
			case <-sigCtx.Done():
				interruptedMu.Lock()
				interrupted = true
				interruptedMu.Unlock()
				return
			case jobs <- order:
			}
		}
	}()

	go func() {
		wg.Wait()
		close(results)
	}()

	report := model.SummaryReport{
		GeneratedAt:     time.Now(),
		CategoryRevenue: make(map[string]float64),
		FailureReasons:  make(map[string]int),
		Results:         make([]model.OrderResult, 0, len(orders)),
	}

	var firstLogErr error
	for res := range results {
		report.TotalOrders++
		report.Results = append(report.Results, res)

		switch res.Status {
		case model.StatusCompleted:
			report.CompletedOrders++
			report.TotalRevenue = round2(report.TotalRevenue + res.Total)
			report.TotalFees = round2(report.TotalFees + res.Fee)
			for cat, amount := range res.CategoryRevenue {
				report.CategoryRevenue[cat] = round2(report.CategoryRevenue[cat] + amount)
			}
		case model.StatusTimedOut:
			report.TimedOutOrders++
			report.FailureReasons[classifyReason(res.ErrorReason)]++
		case model.StatusFailed:
			report.FailedOrders++
			report.FailureReasons[classifyReason(res.ErrorReason)]++
		}

		if e.logger != nil {
			if err := e.logger.Log(res); err != nil && firstLogErr == nil {
				firstLogErr = err
			}
		}
	}

	interruptedMu.Lock()
	report.Interrupted = interrupted
	interruptedMu.Unlock()

	return report, firstLogErr
}

func (e *Engine) processSingle(order model.Order) (res model.OrderResult) {
	start := time.Now()
	res = model.OrderResult{
		OrderID:       order.ID,
		Customer:      order.Customer,
		PaymentMethod: order.PaymentMethod,
		Status:        model.StatusFailed,
	}

	reserved := false
	defer func() {
		if r := recover(); r != nil {
			if reserved {
				e.store.Release(order.Items)
				reserved = false
			}
			res.Status = model.StatusFailed
			res.Subtotal = 0
			res.Fee = 0
			res.Total = 0
			res.CategoryRevenue = nil
			res.ErrorReason = fmt.Sprintf("%s: %v", model.ErrOrderPanic.Error(), r)
		}
		res.DurationMs = time.Since(start).Milliseconds()
		res.Timestamp = time.Now()
	}()

	payer, err := ValidateOrder(order, e.store, e.resolver)
	if err != nil {
		res.ErrorReason = err.Error()
		return res
	}

	reservedProducts, err := e.store.Reserve(order.Items)
	if err != nil {
		res.ErrorReason = err.Error()
		return res
	}
	reserved = true

	// Per-order timeout context is independent from sigCtx so in-flight orders
	// complete gracefully on Ctrl+C (FR-14) while still enforcing FR-13.
	ctx, cancel := context.WithTimeout(context.Background(), e.timeout)
	defer cancel()

	if order.SimulatePanic {
		panic("simüle edilen ödeme/işleme hatası")
	}

	if order.SimulateDelayMs > 0 {
		timer := time.NewTimer(time.Duration(order.SimulateDelayMs) * time.Millisecond)
		defer timer.Stop()
		select {
		case <-timer.C:
		case <-ctx.Done():
			e.store.Release(order.Items)
			reserved = false
			res.Status = model.StatusTimedOut
			res.ErrorReason = fmt.Sprintf("%s (%dms sınırı aşıldı)", model.ErrTimeout.Error(), e.timeout.Milliseconds())
			return res
		}
	}

	var subtotal float64
	categoryRevenue := make(map[string]float64)
	for _, item := range order.Items {
		prod := reservedProducts[item.ProductID]
		lineTotal := prod.Price * float64(item.Quantity)
		subtotal += lineTotal
		categoryRevenue[prod.Category] = round2(categoryRevenue[prod.Category] + lineTotal)
	}
	subtotal = round2(subtotal)

	fee, err := payer.Pay(ctx, subtotal)
	if err != nil {
		e.store.Release(order.Items)
		reserved = false
		if errors.Is(err, context.DeadlineExceeded) {
			res.Status = model.StatusTimedOut
			res.ErrorReason = fmt.Sprintf("%s (%dms sınırı aşıldı)", model.ErrTimeout.Error(), e.timeout.Milliseconds())
			return res
		}
		res.Status = model.StatusFailed
		res.ErrorReason = err.Error()
		return res
	}

	res.Status = model.StatusCompleted
	res.Subtotal = subtotal
	res.Fee = round2(fee)
	res.Total = round2(subtotal + fee)
	res.CategoryRevenue = categoryRevenue
	return res
}

func classifyReason(reason string) string {
	switch {
	case reason == "":
		return "bilinmeyen hata"
	case len(reason) >= len(model.ErrTimeout.Error()) && reason[:len(model.ErrTimeout.Error())] == model.ErrTimeout.Error():
		return model.ErrTimeout.Error()
	case len(reason) >= len(model.ErrOrderPanic.Error()) && reason[:len(model.ErrOrderPanic.Error())] == model.ErrOrderPanic.Error():
		return model.ErrOrderPanic.Error()
	case len(reason) >= len(model.ErrInsufficientStock.Error()) && reason[:len(model.ErrInsufficientStock.Error())] == model.ErrInsufficientStock.Error():
		return model.ErrInsufficientStock.Error()
	case len(reason) >= len(model.ErrProductNotFound.Error()) && reason[:len(model.ErrProductNotFound.Error())] == model.ErrProductNotFound.Error():
		return model.ErrProductNotFound.Error()
	case len(reason) >= len(model.ErrUnknownPaymentMethod.Error()) && reason[:len(model.ErrUnknownPaymentMethod.Error())] == model.ErrUnknownPaymentMethod.Error():
		return model.ErrUnknownPaymentMethod.Error()
	case len(reason) >= len(model.ErrInvalidQuantity.Error()) && reason[:len(model.ErrInvalidQuantity.Error())] == model.ErrInvalidQuantity.Error():
		return model.ErrInvalidQuantity.Error()
	case len(reason) >= len(model.ErrTooManyItems.Error()) && reason[:len(model.ErrTooManyItems.Error())] == model.ErrTooManyItems.Error():
		return model.ErrTooManyItems.Error()
	case len(reason) >= len(model.ErrEmptyOrder.Error()) && reason[:len(model.ErrEmptyOrder.Error())] == model.ErrEmptyOrder.Error():
		return model.ErrEmptyOrder.Error()
	case len(reason) >= len(model.ErrPaymentFailed.Error()) && reason[:len(model.ErrPaymentFailed.Error())] == model.ErrPaymentFailed.Error():
		return model.ErrPaymentFailed.Error()
	default:
		return reason
	}
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}
