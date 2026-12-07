package main

import (
	"errors"
)

var (
	ErrEmptyCart     = errors.New("cart is empty")
	ErrItemNotFound  = errors.New("item not in cart")
	ErrInvalidQty    = errors.New("quantity must be positive")
	ErrPaymentFailed = errors.New("payment failed")
	ErrInvalidCoupon = errors.New("unknown coupon code")
)

type Product struct {
	ID         string
	Name       string
	PriceCents int64
}

// CartItem: same product added twice = one line with qty.
type CartItem struct {
	Product Product
	Qty     int
}

func (ci CartItem) LineTotal() int64 {
	return ci.Product.PriceCents * int64(ci.Qty)
}
