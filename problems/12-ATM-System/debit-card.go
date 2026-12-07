package main

import (
	"sync"
	"sync/atomic"
)

type DebitCard struct {
	CardNumber    int64
	Pin           int64
	CVV           int64
	AccountNumber int64
}

var cardNumberGenerator int64 = 0
var cvvGenerator int64 = 0

func CreateDebitCard(accountNumber int64) *DebitCard {
	return &DebitCard{
		CardNumber:    getCardNumber(),
		Pin:           -1, // sentinel: PIN not yet set
		CVV:           getCVV(),
		AccountNumber: accountNumber,
	}
}

func getCardNumber() int64 {
	return atomic.AddInt64(&cardNumberGenerator, 1)
}

func getCVV() int64 {
	return atomic.AddInt64(&cvvGenerator, 1)
}

type DebitCardManager struct {
	debitCards             map[int64]*DebitCard // cardNumber → DebitCard
	bankAccountToDebitCard map[int64]int64      // accountNumber → cardNumber
	mu                     sync.RWMutex
}

func NewDebitCardManager() *DebitCardManager {
	return &DebitCardManager{
		debitCards:             make(map[int64]*DebitCard),
		bankAccountToDebitCard: make(map[int64]int64),
	}
}

func (m *DebitCardManager) IssueDebitCard(accountNumber int64) (*DebitCard, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, ok := m.bankAccountToDebitCard[accountNumber]; ok {
		return nil, ErrDebitCardAlreadyIssued
	}

	debitCard := CreateDebitCard(accountNumber)
	m.debitCards[debitCard.CardNumber] = debitCard
	m.bankAccountToDebitCard[accountNumber] = debitCard.CardNumber
	return debitCard, nil
}

func (m *DebitCardManager) CreatePin(cardNumber, pin int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	debitCard, ok := m.debitCards[cardNumber]
	if !ok {
		return ErrDebitCardNotFound
	}
	debitCard.Pin = pin
	return nil
}

func (m *DebitCardManager) GetDebitCard(cardNumber int64) (*DebitCard, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	debitCard, ok := m.debitCards[cardNumber]
	if !ok {
		return nil, ErrDebitCardNotFound
	}
	return debitCard, nil
}

// GetCardNumberByAccount returns the card number associated with an account.
func (m *DebitCardManager) GetCardNumberByAccount(accountNumber int64) (int64, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	cardNumber, ok := m.bankAccountToDebitCard[accountNumber]
	if !ok {
		return 0, ErrDebitCardNotFound
	}
	return cardNumber, nil
}

// ValidatePin checks that the PIN on the card is set and matches. Returns error only —
// the bool was always redundant (true iff err == nil).
func (m *DebitCardManager) ValidatePin(cardNumber, pin int64) error {
	m.mu.RLock()
	defer m.mu.RUnlock()

	debitCard, ok := m.debitCards[cardNumber]
	if !ok {
		return ErrDebitCardNotFound
	}
	if debitCard.Pin == -1 {
		return ErrPinNotSet
	}
	if debitCard.Pin != pin {
		return ErrInvalidPin
	}
	return nil
}
