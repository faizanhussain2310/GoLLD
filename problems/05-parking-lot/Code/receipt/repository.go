package receipt

import (
	"errors"
)

var (
	ErrReceiptNotFound = errors.New("receipt not found")
	ErrReceiptAlreadyExists = errors.New("receipt already exists")
)

type ReceiptRepository struct {
	store map[string]*Receipt
}

func NewReceiptRepository() *ReceiptRepository {
	return &ReceiptRepository{
		store: make(map[string]*Receipt),
	}
}

func (rr *ReceiptRepository) save(receipt *Receipt) error {
	if _, ok := rr.store[receipt.Id]; ok {
		return ErrReceiptAlreadyExists
	}
	rr.store[receipt.Id] = receipt
	return nil
}

func (rr *ReceiptRepository) delete(receiptId string) error {
	if _, ok := rr.store[receiptId]; !ok {
		return ErrReceiptNotFound
	}
	delete(rr.store, receiptId)
	return nil
}

func (rr *ReceiptRepository) get(receiptId string) (*Receipt, error) {
	receipt, ok := rr.store[receiptId]
	if !ok {
		return nil, ErrReceiptNotFound
	}
	return receipt, nil
}
