package main

import (
	"fmt"
	"sync"
)

func main() {
	fmt.Println("=== Happy Path ===")
	runHappyPath()

	fmt.Println("\n=== Business Rules ===")
	runBusinessRules()

	fmt.Println("\n=== Concurrency Test (10 goroutines, -race) ===")
	runConcurrencyTest()
}

func runHappyPath() {
	sb := NewStockBrokerage()

	account1 := sb.RegisterUser("Faizan", "faizan@gmail.com")
	account2 := sb.RegisterUser("John", "john@gmail.com")

	if err := sb.Deposit(account1, 200000); err != nil {
		fmt.Println("deposit1 err:", err)
	}
	if err := sb.Deposit(account2, 300000); err != nil {
		fmt.Println("deposit2 err:", err)
	}

	sb.AddStock("AAPL", "Apple", 15000)
	sb.AddStock("GOOGL", "Google", 25000)

	orderId1, err := sb.PlaceOrder(account1, "AAPL", 10, Buy)
	fmt.Println("Buy 10 AAPL @15000:", orderId1, err)
	orderId2, err := sb.PlaceOrder(account2, "GOOGL", 5, Buy)
	fmt.Println("Buy 5 GOOGL @25000:", orderId2, err)

	portfolio1, _ := sb.GetPortfolio(account1)
	portfolio2, _ := sb.GetPortfolio(account2)
	fmt.Println("Portfolio1:", portfolio1)
	fmt.Println("Portfolio2:", portfolio2)

	history1, _ := sb.GetOrderHistory(account1)
	fmt.Println("Account1 order history len:", len(history1))

	sellId, err := sb.PlaceOrder(account1, "AAPL", 4, Sell)
	fmt.Println("Sell 4 AAPL:", sellId, err)
	portfolio1, _ = sb.GetPortfolio(account1)
	fmt.Println("Portfolio1 after sell:", portfolio1)
}

func runBusinessRules() {
	sb := NewStockBrokerage()
	acc := sb.RegisterUser("Test", "t@t.com")
	sb.Deposit(acc, 100000)
	sb.AddStock("AAPL", "Apple", 15000)

	// insufficient funds: 10 shares @ 15000 = 150000 > 100000
	_, err := sb.PlaceOrder(acc, "AAPL", 10, Buy)
	fmt.Println("insufficient funds (want not enough funds):", err)

	// sell without holdings
	_, err = sb.PlaceOrder(acc, "AAPL", 1, Sell)
	fmt.Println("sell without holdings (want insufficient holdings):", err)

	// oversell: buy 2, sell 5
	sb.PlaceOrder(acc, "AAPL", 2, Buy)
	_, err = sb.PlaceOrder(acc, "AAPL", 5, Sell)
	fmt.Println("oversell (want insufficient holdings):", err)

	// unknown stock
	_, err = sb.PlaceOrder(acc, "TSLA", 1, Buy)
	fmt.Println("unknown stock (want stock not found):", err)

	// withdraw more than available
	err = sb.Withdraw(acc, 999999)
	fmt.Println("over-withdraw (want not enough funds):", err)

	// invalid account
	_, err = sb.GetPortfolio(999)
	fmt.Println("bad account (want invalid account):", err)
}

func runConcurrencyTest() {
	sb := NewStockBrokerage()
	acc := sb.RegisterUser("Racer", "r@r.com")
	sb.Deposit(acc, 1000000)
	sb.AddStock("AAPL", "Apple", 15000)

	var wg sync.WaitGroup
	errs := make(chan error, 100)
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 10; j++ {
				if _, err := sb.PlaceOrder(acc, "AAPL", 1, Buy); err != nil {
					errs <- err
				}
				if _, err := sb.PlaceOrder(acc, "AAPL", 1, Sell); err != nil {
					errs <- err
				}
			}
		}()
	}
	wg.Wait()
	close(errs)

	portfolio, _ := sb.GetPortfolio(acc)
	history, _ := sb.GetOrderHistory(acc)
	fmt.Printf("AAPL holdings after 100 buy+sell pairs: %d (want 0)\n", portfolio["AAPL"])
	fmt.Printf("Order history len: %d (want 200)\n", len(history))
	errorCount := 0
	for err := range errs {
		errorCount++
		_ = err
	}
	fmt.Println("Unexpected errors:", errorCount)
}
