package receipt

import (
	"math/rand"
	"time"
)

type ReceiptService struct {
	repository *ReceiptRepository
}

func NewReceiptService(repository *ReceiptRepository) *ReceiptService {
	return &ReceiptService{
		repository: repository,
	}
}

func (rs *ReceiptService) GenerateReceipt(paymentId, ticketId string) (*Receipt, error) {
	// receiptId will be generated randomly
	receipt := &Receipt{
		Id:        generateReceiptId(),
		PaymentId: paymentId,
		TicketId:  ticketId,
		
	}
	if err := rs.repository.save(receipt); err != nil {
		return nil, err
	}
	return receipt, nil
}

func (rs *ReceiptService) GetReceipt(id string) (*Receipt, error) {
	return rs.repository.get(id)
}

func (rs *ReceiptService) DeleteReceipt(id string) error {
	return rs.repository.delete(id)
}

func generateReceiptId() string {
	// receiptId will be generated randomly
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