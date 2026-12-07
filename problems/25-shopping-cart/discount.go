package main

// Discount is the strategy seam: new discount type = new struct, checkout unchanged.
type Discount interface {
	// Apply receives the cart (for item-aware discounts) and the running
	// subtotal; returns the amount to subtract for THIS discount.
	Apply(cart *Cart, subtotal int64) int64
}

type PercentOff struct {
	Pct int // 10 = 10%
}

func (d PercentOff) Apply(_ *Cart, subtotal int64) int64 {
	return subtotal * int64(d.Pct) / 100
}

type FlatOff struct {
	AmountCents int64
}

func (d FlatOff) Apply(_ *Cart, _ int64) int64 {
	return d.AmountCents
}

// BuyXGetY: X units of a product → Y cheapest units of it free.
type BuyXGetY struct {
	ProductID string
	X, Y      int
}

func (d BuyXGetY) Apply(c *Cart, _ int64) int64 {
	for _, it := range c.Snapshot() {
		if it.Product.ID != d.ProductID {
			continue
		}
		free := (it.Qty / (d.X + d.Y)) * d.Y // complete groups only
		return int64(free) * it.Product.PriceCents
	}
	return 0
}

// CouponRegistry: a coupon is just a named discount.
type CouponRegistry struct {
	coupons map[string]Discount
}

func NewCouponRegistry() *CouponRegistry {
	return &CouponRegistry{coupons: make(map[string]Discount)}
}

func (r *CouponRegistry) Register(code string, d Discount) {
	r.coupons[code] = d
}

func (r *CouponRegistry) Lookup(code string) (Discount, error) {
	d, ok := r.coupons[code]
	if !ok {
		return nil, ErrInvalidCoupon
	}
	return d, nil
}
