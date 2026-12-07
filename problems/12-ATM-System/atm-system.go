package main

import (
	"sync"
)

type ATMSystem interface {
	CreateAccount(name, DOB string) *BankAccount
	IssueDebitCard(accountNumber int64) (*DebitCard, error)
	CreatePin(cardNumber, pin int64) error
	AddChangeToATM(denominations map[ChangeDenomination]int64)
	GetAccountBalance(cardNumber int64) (int64, error)
	// SendMoney requires the sender's card number and PIN for authentication.
	SendMoney(senderCardNumber, receiverAccountNumber, pin, amount int64) error
	AddMoneyToAccount(accountNumber int64, amount int64) error
	WithdrawMoneyFromAccount(cardNumber, pin, amount int64) (map[ChangeDenomination]int64, error)
}

var _ ATMSystem = (*ATMImpl)(nil)

type ATMImpl struct {
	mu                 sync.Mutex
	bankAccountManager *BankAccountManager
	debitCardManager   *DebitCardManager
	cashDispenser      *CashDispenser
}

func CreateATMSystem(bankAccountManager *BankAccountManager, debitCardManager *DebitCardManager, cashDispenser *CashDispenser) *ATMImpl {
	return &ATMImpl{
		bankAccountManager: bankAccountManager,
		debitCardManager:   debitCardManager,
		cashDispenser:      cashDispenser,
	}
}

func (a *ATMImpl) CreateAccount(name, DOB string) *BankAccount {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.bankAccountManager.CreateAccount(name, DOB)
}

func (a *ATMImpl) IssueDebitCard(accountNumber int64) (*DebitCard, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.debitCardManager.IssueDebitCard(accountNumber)
}

func (a *ATMImpl) CreatePin(cardNumber, pin int64) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.debitCardManager.CreatePin(cardNumber, pin)
}

func (a *ATMImpl) AddChangeToATM(denominations map[ChangeDenomination]int64) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.cashDispenser.AddCash(denominations)
}

// GetAccountBalance looks up via card number → account number → balance.
func (a *ATMImpl) GetAccountBalance(cardNumber int64) (int64, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	card, err := a.debitCardManager.GetDebitCard(cardNumber)
	if err != nil {
		return 0, err
	}
	account, err := a.bankAccountManager.GetAccount(card.AccountNumber)
	if err != nil {
		return 0, err
	}
	return account.Balance, nil
}

// SendMoney authenticates via senderCardNumber + PIN, then transfers amount
// from the sender's account to the receiver's account.
// Auth is checked BEFORE balance to avoid leaking account information.
func (a *ATMImpl) SendMoney(senderCardNumber, receiverAccountNumber, pin, amount int64) error {
	a.mu.Lock()
	defer a.mu.Unlock()

	// 1. Authenticate sender first
	if err := a.debitCardManager.ValidatePin(senderCardNumber, pin); err != nil {
		return err
	}

	// 2. Resolve sender card → account number
	senderCard, err := a.debitCardManager.GetDebitCard(senderCardNumber)
	if err != nil {
		return err
	}

	// 3. Verify receiver exists
	if _, err := a.bankAccountManager.GetAccount(receiverAccountNumber); err != nil {
		return err
	}

	// 4. Transfer (Withdraw re-checks balance atomically under its own lock)
	if err := a.bankAccountManager.Withdraw(senderCard.AccountNumber, amount); err != nil {
		return err
	}
	return a.bankAccountManager.Deposit(receiverAccountNumber, amount)
}

// AddMoneyToAccount deposits cash to an account by account number (e.g. at a counter).
func (a *ATMImpl) AddMoneyToAccount(accountNumber int64, amount int64) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	// Use Deposit() — holds the write lock during mutation, no direct pointer mutation.
	return a.bankAccountManager.Deposit(accountNumber, amount)
}

// WithdrawMoneyFromAccount is the core ATM operation.
// Order: authenticate → deduct balance → dispense cash.
// Deducting before dispensing ensures no cash is given out if the account
// can't cover the amount. On dispense failure we roll back the deduction.
func (a *ATMImpl) WithdrawMoneyFromAccount(cardNumber, pin, amount int64) (map[ChangeDenomination]int64, error) {
	a.mu.Lock()
	defer a.mu.Unlock()

	// 1. Authenticate
	if err := a.debitCardManager.ValidatePin(cardNumber, pin); err != nil {
		return nil, err
	}

	// 2. Resolve card → account
	card, err := a.debitCardManager.GetDebitCard(cardNumber)
	if err != nil {
		return nil, err
	}

	// 3. Deduct balance first — this also enforces the sufficient-funds check.
	if err := a.bankAccountManager.Withdraw(card.AccountNumber, amount); err != nil {
		return nil, err
	}

	// 4. Dispense cash. If the ATM can't make change, roll back the deduction.
	denominations, err := a.cashDispenser.DispenseCash(amount)
	if err != nil {
		_ = a.bankAccountManager.Deposit(card.AccountNumber, amount) // rollback
		return nil, err
	}

	return denominations, nil
}
