package main

import (
	"errors"
	"sync"
	"testing"
)

// ── helpers ───────────────────────────────────────────────────────────────────

func newATM(fiveHundred, twoHundred, hundred int64) *ATMImpl {
	return CreateATMSystem(
		NewBankAccountManager(),
		NewDebitCardManager(),
		NewCashDispenser(WithInitialCash(map[ChangeDenomination]int64{
			FiveHundredRuppee: fiveHundred,
			TwoHundredRuppee:  twoHundred,
			HundredRuppee:     hundred,
		})),
	)
}

// setup creates an ATM with an account, card, PIN, and initial deposit.
// Returns (atm, cardNumber).
func setup(t *testing.T, depositAmount int64) (*ATMImpl, int64) {
	t.Helper()
	atm := newATM(10, 10, 10)
	acc := atm.CreateAccount("Tester", "2000-01-01")
	card, err := atm.IssueDebitCard(acc.AccountNumber)
	if err != nil {
		t.Fatal(err)
	}
	if err := atm.CreatePin(card.CardNumber, 1234); err != nil {
		t.Fatal(err)
	}
	if err := atm.AddMoneyToAccount(acc.AccountNumber, depositAmount); err != nil {
		t.Fatal(err)
	}
	return atm, card.CardNumber
}

// ── account / card setup ──────────────────────────────────────────────────────

func TestCreateAccount_UniqueNumbers(t *testing.T) {
	atm := newATM(0, 0, 0)
	a := atm.CreateAccount("A", "d")
	b := atm.CreateAccount("B", "d")
	if a.AccountNumber == b.AccountNumber {
		t.Fatal("expected unique account numbers")
	}
}

func TestIssueDebitCard_OncePerAccount(t *testing.T) {
	atm := newATM(0, 0, 0)
	acc := atm.CreateAccount("A", "d")
	if _, err := atm.IssueDebitCard(acc.AccountNumber); err != nil {
		t.Fatal(err)
	}
	_, err := atm.IssueDebitCard(acc.AccountNumber)
	if !errors.Is(err, ErrDebitCardAlreadyIssued) {
		t.Fatalf("expected ErrDebitCardAlreadyIssued, got %v", err)
	}
}

func TestCreatePin_UnknownCard(t *testing.T) {
	atm := newATM(0, 0, 0)
	if err := atm.CreatePin(99999, 1234); !errors.Is(err, ErrDebitCardNotFound) {
		t.Fatalf("expected ErrDebitCardNotFound, got %v", err)
	}
}

// ── balance ───────────────────────────────────────────────────────────────────

func TestGetBalance_AfterDeposit(t *testing.T) {
	atm, card := setup(t, 1000)
	bal, err := atm.GetAccountBalance(card)
	if err != nil || bal != 1000 {
		t.Fatalf("expected 1000, got %d err=%v", bal, err)
	}
}

func TestGetBalance_UnknownCard(t *testing.T) {
	atm := newATM(0, 0, 0)
	_, err := atm.GetAccountBalance(9999)
	if !errors.Is(err, ErrDebitCardNotFound) {
		t.Fatalf("expected ErrDebitCardNotFound, got %v", err)
	}
}

// ── withdrawal ────────────────────────────────────────────────────────────────

func TestWithdraw_HappyPath(t *testing.T) {
	atm, card := setup(t, 1000)
	result, err := atm.WithdrawMoneyFromAccount(card, 1234, 700)
	if err != nil {
		t.Fatal(err)
	}
	total := int64(0)
	for denom, count := range result {
		total += int64(denom) * count
	}
	if total != 700 {
		t.Fatalf("dispensed ₹%d, expected ₹700", total)
	}
	bal, _ := atm.GetAccountBalance(card)
	if bal != 300 {
		t.Fatalf("expected balance 300, got %d", bal)
	}
}

func TestWithdraw_WrongPin(t *testing.T) {
	atm, card := setup(t, 1000)
	_, err := atm.WithdrawMoneyFromAccount(card, 9999, 100)
	if !errors.Is(err, ErrInvalidPin) {
		t.Fatalf("expected ErrInvalidPin, got %v", err)
	}
}

func TestWithdraw_PinNotSet(t *testing.T) {
	atm := newATM(10, 10, 10)
	acc := atm.CreateAccount("NoPin", "d")
	card, _ := atm.IssueDebitCard(acc.AccountNumber)
	_ = atm.AddMoneyToAccount(acc.AccountNumber, 500)
	_, err := atm.WithdrawMoneyFromAccount(card.CardNumber, 0, 100)
	if !errors.Is(err, ErrPinNotSet) {
		t.Fatalf("expected ErrPinNotSet, got %v", err)
	}
}

func TestWithdraw_InsufficientFunds(t *testing.T) {
	atm, card := setup(t, 100)
	_, err := atm.WithdrawMoneyFromAccount(card, 1234, 500)
	if !errors.Is(err, ErrInsufficientFunds) {
		t.Fatalf("expected ErrInsufficientFunds, got %v", err)
	}
	// Balance must be unchanged
	bal, _ := atm.GetAccountBalance(card)
	if bal != 100 {
		t.Fatalf("balance changed after failed withdrawal: %d", bal)
	}
}

func TestWithdraw_ATMInsufficientChange_RollsBackBalance(t *testing.T) {
	// ATM has no cash at all
	atm := CreateATMSystem(
		NewBankAccountManager(),
		NewDebitCardManager(),
		NewCashDispenser(), // empty
	)
	acc := atm.CreateAccount("A", "d")
	card, _ := atm.IssueDebitCard(acc.AccountNumber)
	_ = atm.CreatePin(card.CardNumber, 1234)
	_ = atm.AddMoneyToAccount(acc.AccountNumber, 1000)

	_, err := atm.WithdrawMoneyFromAccount(card.CardNumber, 1234, 500)
	if !errors.Is(err, ErrInsufficientChange) {
		t.Fatalf("expected ErrInsufficientChange, got %v", err)
	}
	// Rollback: balance must be intact
	bal, _ := atm.GetAccountBalance(card.CardNumber)
	if bal != 1000 {
		t.Fatalf("rollback failed: balance is %d, expected 1000", bal)
	}
}

// ── send money ────────────────────────────────────────────────────────────────

func TestSendMoney_HappyPath(t *testing.T) {
	atm := newATM(0, 0, 0)
	alice := atm.CreateAccount("Alice", "d")
	bob := atm.CreateAccount("Bob", "d")
	aliceCard, _ := atm.IssueDebitCard(alice.AccountNumber)
	_ = atm.CreatePin(aliceCard.CardNumber, 1111)
	_ = atm.AddMoneyToAccount(alice.AccountNumber, 1000)
	_ = atm.AddMoneyToAccount(bob.AccountNumber, 0)

	if err := atm.SendMoney(aliceCard.CardNumber, bob.AccountNumber, 1111, 400); err != nil {
		t.Fatal(err)
	}
	bobCard, _ := atm.IssueDebitCard(bob.AccountNumber)
	_ = atm.CreatePin(bobCard.CardNumber, 2222)

	aliceBal, _ := atm.GetAccountBalance(aliceCard.CardNumber)
	bobBal, _ := atm.GetAccountBalance(bobCard.CardNumber)
	if aliceBal != 600 {
		t.Fatalf("alice balance: expected 600, got %d", aliceBal)
	}
	if bobBal != 400 {
		t.Fatalf("bob balance: expected 400, got %d", bobBal)
	}
}

func TestSendMoney_WrongPin(t *testing.T) {
	atm := newATM(0, 0, 0)
	alice := atm.CreateAccount("Alice", "d")
	bob := atm.CreateAccount("Bob", "d")
	aliceCard, _ := atm.IssueDebitCard(alice.AccountNumber)
	_ = atm.CreatePin(aliceCard.CardNumber, 1111)
	_ = atm.AddMoneyToAccount(alice.AccountNumber, 1000)

	err := atm.SendMoney(aliceCard.CardNumber, bob.AccountNumber, 9999, 400)
	if !errors.Is(err, ErrInvalidPin) {
		t.Fatalf("expected ErrInvalidPin, got %v", err)
	}
}

func TestSendMoney_InsufficientFunds(t *testing.T) {
	atm := newATM(0, 0, 0)
	alice := atm.CreateAccount("Alice", "d")
	bob := atm.CreateAccount("Bob", "d")
	aliceCard, _ := atm.IssueDebitCard(alice.AccountNumber)
	_ = atm.CreatePin(aliceCard.CardNumber, 1111)
	_ = atm.AddMoneyToAccount(alice.AccountNumber, 100)

	err := atm.SendMoney(aliceCard.CardNumber, bob.AccountNumber, 1111, 9999)
	if !errors.Is(err, ErrInsufficientFunds) {
		t.Fatalf("expected ErrInsufficientFunds, got %v", err)
	}
}

// ── cash dispenser ─────────────────────────────────────────────────────────────

func TestDispenseCash_ExactChange(t *testing.T) {
	cd := NewCashDispenser(WithInitialCash(map[ChangeDenomination]int64{
		FiveHundredRuppee: 2,
		TwoHundredRuppee:  2,
		HundredRuppee:     5,
	}))
	result, err := cd.DispenseCash(800)
	if err != nil {
		t.Fatal(err)
	}
	total := int64(0)
	for denom, count := range result {
		total += int64(denom) * count
	}
	if total != 800 {
		t.Fatalf("dispensed ₹%d, expected ₹800", total)
	}
}

func TestDispenseCash_CannotMakeChange(t *testing.T) {
	// ATM only has ₹500 notes, amount is ₹300 — impossible
	cd := NewCashDispenser(WithInitialCash(map[ChangeDenomination]int64{
		FiveHundredRuppee: 5,
	}))
	_, err := cd.DispenseCash(300)
	if !errors.Is(err, ErrInsufficientChange) {
		t.Fatalf("expected ErrInsufficientChange, got %v", err)
	}
}

// ── concurrency / race detector ───────────────────────────────────────────────

func TestConcurrent_NoRace(t *testing.T) {
	atm, card := setup(t, 100000)
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _ = atm.WithdrawMoneyFromAccount(card, 1234, 100)
			_, _ = atm.GetAccountBalance(card)
		}()
	}
	wg.Wait()
	// Run with: go test -race ./...
}
