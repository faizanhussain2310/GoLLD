package payment

import (
	"time"
)

type Payment struct {
	Id string
	TicketId string
	Amount float64
}

// Adapter Pattern
type PaymentGateway interface {
	gatewayName() string
	processPayment(payment *Payment) error
}

type Stripe struct{}

func (s *Stripe) gatewayName() string {
	return "Stripe"
}

func (s *Stripe) processPayment(payment *Payment) error {
	// simulate payment processing
	time.Sleep(time.Second * 2)
	return nil
}

type Razorpay struct{}

func (r *Razorpay) gatewayName() string {
	return "Razorpay"
}

func (r *Razorpay) processPayment(payment *Payment) error {
	// simulate payment processing
	time.Sleep(time.Second * 2)
	return nil
}