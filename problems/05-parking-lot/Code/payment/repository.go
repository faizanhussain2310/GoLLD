package payment

import (
	"errors"
)

var (
	ErrPaymentNotFound = errors.New("payment not found")
	ErrPaymentAlreadyExists = errors.New("payment already exists")
)

type PaymentRepository struct {
	store map[string]*Payment
}

func NewPaymentRepository() *PaymentRepository {
	return &PaymentRepository{
		store: make(map[string]*Payment),
	}
}

func (pr *PaymentRepository) save(payment *Payment) error {
	if _, ok := pr.store[payment.Id]; ok {
		return ErrPaymentAlreadyExists
	}
	pr.store[payment.Id] = payment
	return nil
}

func (pr *PaymentRepository) get(id string) (*Payment, error) {
	if payment, ok := pr.store[id]; !ok {
		return nil, ErrPaymentNotFound
	} else {
		return payment, nil
	}
}

func (pr *PaymentRepository) delete(id string) error {
	if _, ok := pr.store[id]; !ok {
		return ErrPaymentNotFound
	}
	delete(pr.store, id)
	return nil
}
