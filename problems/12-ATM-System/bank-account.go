package main

import (
	"sync/atomic"
	"sync"
)

type BankAccount struct {
	name string
	DOB  string
	AccountNumber int64
	Balance       int64
}

var accountNumberGenerator int64 = 0

func OpenBankAccount(name, DOB string) (*BankAccount) {
	return &BankAccount{
		name: name,
		DOB:  DOB,
		AccountNumber: getAccountNumber(),
	}
}

func getAccountNumber() int64 {
	return atomic.AddInt64(&accountNumberGenerator, 1)
}

type BankAccountManager struct {
	accounts map[int64]*BankAccount
	mu       sync.RWMutex
}

func NewBankAccountManager() *BankAccountManager {
	return &BankAccountManager{
		accounts: make(map[int64]*BankAccount),
	}
}

func (m *BankAccountManager) CreateAccount(name, DOB string) *BankAccount {
	m.mu.Lock()
	defer m.mu.Unlock()
	account := OpenBankAccount(name, DOB)
	m.accounts[account.AccountNumber] = account
	return account
}

func (m *BankAccountManager) GetAccount(accountNumber int64) (*BankAccount, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if account, ok := m.accounts[accountNumber]; ok {
		return account, nil
	}
	return nil, ErrAccountNotFound
}

func (m *BankAccountManager) Withdraw(accountNumber int64, amount int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	account, ok := m.accounts[accountNumber]
	if !ok {
		return ErrAccountNotFound
	}
	if account.Balance < amount {
		return ErrInsufficientFunds
	}
	account.Balance -= amount
	return nil
}

func (m *BankAccountManager) Deposit(accountNumber int64, amount int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	account, ok := m.accounts[accountNumber]
	if !ok {
		return ErrAccountNotFound
	}
	account.Balance += amount
	return nil
}

