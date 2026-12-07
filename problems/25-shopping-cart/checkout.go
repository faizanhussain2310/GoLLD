package main

import "fmt"

// PaymentMethod: same strategy pattern as Discount — say that out loud.
type PaymentMethod interface {
	Pay(amountCents int64) error
}

type UPIPayment struct {
	Failed bool // simulate a failing method in the demo
}

func (p UPIPayment) Pay(amount int64) error {
	if p.Failed {
		return ErrPaymentFailed
	}
	fmt.Printf("  UPI paid ₹%d.%02d\n", amount/100, amount%100)
	return nil
}

type CardPayment struct{}

func (p CardPayment) Pay(amount int64) error {
	fmt.Printf("  Card paid ₹%d.%02d\n", amount/100, amount%100)
	return nil
}

type ReceiptLine struct {
	Desc  string
	Cents int64
}

type Receipt struct {
	SubtotalCents int64
	DiscountLines []ReceiptLine
	TotalCents    int64
}

// Checkout applies discounts in the given order, floors at zero, pays,
// and only clears the cart AFTER payment confirms.
func Checkout(cart *Cart, discounts []Discount, pay PaymentMethod) (*Receipt, error) {
	if cart.IsEmpty() {
		return nil, ErrEmptyCart
	}

	sub := cart.Subtotal()
	rec := &Receipt{SubtotalCents: sub}

	for _, d := range discounts {
		amt := d.Apply(cart, sub)
		if amt > sub {
			amt = sub // discounts never make the total negative
		}
		sub -= amt
		rec.DiscountLines = append(rec.DiscountLines,
			ReceiptLine{Desc: fmt.Sprintf("%T", d), Cents: amt})
	}
	rec.TotalCents = sub

	if err := pay.Pay(sub); err != nil {
		// payment failed → cart survives intact
		return nil, err
	}
	cart.mu.Lock()
	cart.clear()
	cart.mu.Unlock()
	return rec, nil
}
