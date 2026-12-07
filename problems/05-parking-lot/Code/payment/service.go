package payment

import (
	"math/rand"
	"time"
)


type PaymentService struct {
	repository *PaymentRepository
	paymentGateway PaymentGateway
}

func NewPaymentService(repository *PaymentRepository, paymentGateway PaymentGateway) *PaymentService {
	return &PaymentService{repository: repository, paymentGateway: paymentGateway}
}

func (ps *PaymentService) CreatePayment(ticketId string, amount float64) (*Payment, error) {
	// paymentId will be generated randomly
	payment := &Payment{
		Id:     generatePaymentId(),
		TicketId: ticketId,
		Amount: amount,
	}
	err := ps.repository.save(payment)
	return payment, err
}


func (ps *PaymentService) GetPayment(paymentId string) (*Payment, error) {
	return ps.repository.get(paymentId)
}

func (ps *PaymentService) DeletePayment(paymentId string) error {
	return ps.repository.delete(paymentId)
}

func (ps *PaymentService) ProcessPayment(paymentId string) error {
	payment, err := ps.repository.get(paymentId)
	if err != nil {
		return err
	}
	err = ps.paymentGateway.processPayment(payment)
	return err
}

func generatePaymentId() string {
	// paymentId will be generated randomly
	paymentId := randString(rand.Intn(11))
	return paymentId
}

func randString(n int) string {
	rand.Seed(time.Now().UnixNano())
	chars := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	result := make([]byte, n)
	for i := range n {
		result[i] = chars[rand.Intn(len(chars))]
	}
	return string(result)
}