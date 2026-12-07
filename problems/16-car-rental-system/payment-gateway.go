package main

import "time"

type PaymentMethod string

const (
	CREDIT_CARD PaymentMethod = "credit_card"
	DEBIT_CARD  PaymentMethod = "debit_card"
	UPI         PaymentMethod = "upi"
)

type PaymentGateway interface {
	ProcessPayment(amount float64, method PaymentMethod) error
}

var _ PaymentGateway = (*RazorpayGateway)(nil)
var _ PaymentGateway = (*StripeGateway)(nil)

type RazorpayGateway struct {
	apiKey    string
	secretKey string
}

func NewRazorpayGateway(apiKey, secretKey string) *RazorpayGateway {
	return &RazorpayGateway{
		apiKey:    apiKey,
		secretKey: secretKey,
	}
}

func (r *RazorpayGateway) ProcessPayment(amount float64, method PaymentMethod) error {
	switch method {
	case CREDIT_CARD, DEBIT_CARD:
		time.Sleep(time.Second * 5)
	case UPI:
		time.Sleep(time.Second * 3)
	default:
		return ErrInvalidPaymentMethod
	}
	return nil
}

type StripeGateway struct {
	apiKey    string
	secretKey string
}

func NewStripeGateway(apiKey, secretKey string) *StripeGateway {
	return &StripeGateway{
		apiKey:    apiKey,
		secretKey: secretKey,
	}
}

func (s *StripeGateway) ProcessPayment(amount float64, method PaymentMethod) error {
	switch method {
	case CREDIT_CARD, DEBIT_CARD:
		time.Sleep(time.Second * 7)
	case UPI:
		time.Sleep(time.Second * 1)
	default:
		return ErrInvalidPaymentMethod
	}
	return nil
}
