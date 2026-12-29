// Package model defines domain data types and sentinel errors for godepo.
package model

import "errors"

// Sentinel errors used across packages for consistent error handling.
var (
	ErrProductNotFound      = errors.New("ürün bulunamadı")
	ErrInsufficientStock    = errors.New("yetersiz stok")
	ErrEmptyOrder           = errors.New("sipariş boş olamaz")
	ErrInvalidQuantity      = errors.New("ürün adedi 0'dan büyük olmalı")
	ErrTooManyItems         = errors.New("sipariş en fazla 10 farklı ürün içerebilir")
	ErrUnknownPaymentMethod = errors.New("bilinmeyen ödeme yöntemi")
	ErrPaymentFailed        = errors.New("ödeme başarısız")
	ErrInsufficientBalance  = errors.New("yetersiz cüzdan bakiyesi")
	ErrTimeout              = errors.New("sipariş zaman aşımına uğradı")
	ErrOrderPanic           = errors.New("sipariş işlenirken beklenmeyen hata (panik)")
)
