package main

import (
	"fmt"
	"sync"
)

func main() {
	tee := Product{"P1", "T-Shirt", 50000}  // ₹500
	jeans := Product{"P2", "Jeans", 200000} // ₹2000

	cart := NewCart("user-1")

	// 1. add / bump qty / update / remove
	cart.AddItem(tee, 2)
	cart.AddItem(tee, 1) // bump: 3 tees
	cart.AddItem(jeans, 1)
	cart.RemoveItem("P2")
	cart.AddItem(jeans, 2)
	for _, it := range cart.Snapshot() {
		fmt.Printf("%s x%d = ₹%d\n", it.Product.Name, it.Qty, it.LineTotal()/100)
	}
	fmt.Printf("subtotal: ₹%d\n", cart.Subtotal()/100)

	// 2. discounts: 10% off, then ₹100 flat — order fixed by the caller
	coupons := NewCouponRegistry()
	coupons.Register("SAVE10", PercentOff{Pct: 10})
	coupons.Register("FLAT100", FlatOff{AmountCents: 10000})
	d10, _ := coupons.Lookup("SAVE10")
	dFlat, _ := coupons.Lookup("FLAT100")

	// 3. failed payment → cart survives
	fmt.Println("\npayment failure:")
	if _, err := Checkout(cart, []Discount{d10}, UPIPayment{Failed: true}); err != nil {
		fmt.Println("  ", err)
	}
	fmt.Println("cart still has", len(cart.Snapshot()), "items")

	// 4. successful checkout with itemized receipt
	fmt.Println("\nsuccessful checkout:")
	rec, _ := Checkout(cart, []Discount{d10, dFlat}, CardPayment{})
	for _, l := range rec.DiscountLines {
		fmt.Printf("  discount %-12s -₹%d\n", l.Desc, l.Cents/100)
	}
	fmt.Printf("  paid total: ₹%d\n", rec.TotalCents/100)
	fmt.Println("cart empty after checkout:", cart.IsEmpty())

	// 5. BuyXGetY works on cart contents
	cart.AddItem(tee, 5) // buy 3 get 1 → one group of 4 → 1 free
	bogo := BuyXGetY{ProductID: "P1", X: 3, Y: 1}
	rec2, _ := Checkout(cart, []Discount{bogo}, CardPayment{})
	fmt.Printf("\nBuyXGetY discount: ₹%d, paid ₹%d\n", rec2.DiscountLines[0].Cents/100, rec2.TotalCents/100)

	// 6. concurrency: 10 goroutines mutate one cart
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			if n%2 == 0 {
				cart.AddItem(tee, 1)
			} else {
				cart.UpdateQty("P1", 1)
			}
		}(i)
	}
	wg.Wait()
	fmt.Println("\nafter 10 concurrent mutations, tee qty:", func() int {
		for _, it := range cart.Snapshot() {
			if it.Product.ID == "P1" {
				return it.Qty
			}
		}
		return 0
	}())
}
