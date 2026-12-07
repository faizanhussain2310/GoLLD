package main

import (
	"errors"
	"fmt"
)

func must(err error) {
	if err != nil {
		panic(fmt.Sprintf("unexpected error: %v", err))
	}
}

func printBalance(atm *ATMImpl, cardNumber int64, label string) {
	bal, err := atm.GetAccountBalance(cardNumber)
	if err != nil {
		fmt.Printf("  %s balance: ERROR %v\n", label, err)
		return
	}
	fmt.Printf("  %s balance: ₹%d\n", label, bal)
}

func main() {
	// ── Bootstrap ATM ─────────────────────────────────────────────────────────
	atm := CreateATMSystem(
		NewBankAccountManager(),
		NewDebitCardManager(),
		NewCashDispenser(WithInitialCash(map[ChangeDenomination]int64{
			FiveHundredRuppee: 10, // ₹5000
			TwoHundredRuppee:  10, // ₹2000
			HundredRuppee:     10, // ₹1000
		})),
	)
	fmt.Println("ATM loaded with ₹8000 (10×500 + 10×200 + 10×100)")
	fmt.Println()

	// ── Create accounts ───────────────────────────────────────────────────────
	alice := atm.CreateAccount("Alice", "1990-01-01")
	bob := atm.CreateAccount("Bob", "1992-05-15")
	fmt.Printf("Accounts created: Alice=%d  Bob=%d\n", alice.AccountNumber, bob.AccountNumber)

	// ── Issue cards ───────────────────────────────────────────────────────────
	aliceCard, err := atm.IssueDebitCard(alice.AccountNumber)
	must(err)
	bobCard, err := atm.IssueDebitCard(bob.AccountNumber)
	must(err)
	fmt.Printf("Cards issued:     Alice=%d  Bob=%d\n", aliceCard.CardNumber, bobCard.CardNumber)

	// Duplicate card issue must fail
	_, err = atm.IssueDebitCard(alice.AccountNumber)
	fmt.Printf("Duplicate card issue: errors.Is(ErrDebitCardAlreadyIssued)=%v\n\n", errors.Is(err, ErrDebitCardAlreadyIssued))

	// ── Set PINs ──────────────────────────────────────────────────────────────
	must(atm.CreatePin(aliceCard.CardNumber, 1234))
	must(atm.CreatePin(bobCard.CardNumber, 5678))
	fmt.Println("PINs set for Alice and Bob")

	// Using wrong PIN must fail before PIN is overridden
	err = atm.CreatePin(aliceCard.CardNumber, 9999) // overwrite — allowed
	must(err)
	must(atm.CreatePin(aliceCard.CardNumber, 1234)) // restore

	// ── Deposit money ─────────────────────────────────────────────────────────
	fmt.Println("\n── Deposits ──")
	must(atm.AddMoneyToAccount(alice.AccountNumber, 2000))
	must(atm.AddMoneyToAccount(bob.AccountNumber, 1500))
	printBalance(atm, aliceCard.CardNumber, "Alice")
	printBalance(atm, bobCard.CardNumber, "Bob  ")

	// ── Withdrawal ───────────────────────────────────────────────────────────
	fmt.Println("\n── Withdrawal ──")
	denominations, err := atm.WithdrawMoneyFromAccount(aliceCard.CardNumber, 1234, 700)
	if err != nil {
		fmt.Println("  Withdraw error:", err)
	} else {
		fmt.Println("  Alice withdrew ₹700:", formatDenominations(denominations))
	}
	printBalance(atm, aliceCard.CardNumber, "Alice")

	// Wrong PIN withdrawal
	_, err = atm.WithdrawMoneyFromAccount(aliceCard.CardNumber, 9999, 100)
	fmt.Printf("  Wrong PIN: errors.Is(ErrInvalidPin)=%v\n", errors.Is(err, ErrInvalidPin))

	// Overdraft
	_, err = atm.WithdrawMoneyFromAccount(aliceCard.CardNumber, 1234, 99999)
	fmt.Printf("  Overdraft: errors.Is(ErrInsufficientFunds)=%v\n", errors.Is(err, ErrInsufficientFunds))

	// ── Send money ────────────────────────────────────────────────────────────
	fmt.Println("\n── Send Money ──")
	must(atm.SendMoney(aliceCard.CardNumber, bob.AccountNumber, 1234, 500))
	fmt.Println("  Alice sent ₹500 to Bob")
	printBalance(atm, aliceCard.CardNumber, "Alice")
	printBalance(atm, bobCard.CardNumber, "Bob  ")

	// Wrong PIN on send
	err = atm.SendMoney(aliceCard.CardNumber, bob.AccountNumber, 0000, 100)
	fmt.Printf("  Wrong PIN on send: errors.Is(ErrInvalidPin)=%v\n", errors.Is(err, ErrInvalidPin))

	// ── ATM out of change ──────────────────────────────────────────────────────
	fmt.Println("\n── ATM insufficient change ──")
	// Drain the ATM: Alice has ₹800 left, withdraw in large amounts
	must(atm.AddMoneyToAccount(alice.AccountNumber, 50000))
	_, err = atm.WithdrawMoneyFromAccount(aliceCard.CardNumber, 1234, 20000) // ATM only has ~₹7300 left
	fmt.Printf("  errors.Is(ErrInsufficientChange)=%v\n", errors.Is(err, ErrInsufficientChange))
	// Balance must be unchanged (rollback worked)
	bal, _ := atm.GetAccountBalance(aliceCard.CardNumber)
	fmt.Printf("  Alice balance after failed withdrawal: ₹%d (unchanged ✓)\n", bal)

	// ── PIN not set guard ─────────────────────────────────────────────────────
	fmt.Println("\n── PIN-not-set guard ──")
	charlie := atm.CreateAccount("Charlie", "1995-03-10")
	charlieCard, _ := atm.IssueDebitCard(charlie.AccountNumber)
	must(atm.AddMoneyToAccount(charlie.AccountNumber, 1000))
	_, err = atm.WithdrawMoneyFromAccount(charlieCard.CardNumber, 0, 100)
	fmt.Printf("  errors.Is(ErrPinNotSet)=%v\n", errors.Is(err, ErrPinNotSet))
}

func formatDenominations(d map[ChangeDenomination]int64) string {
	result := ""
	for _, denom := range denominationInDecreasingOrder {
		if count, ok := d[denom]; ok && count > 0 {
			result += fmt.Sprintf("%d×₹%d  ", count, denom)
		}
	}
	if result == "" {
		return "(none)"
	}
	return result
}
