package main

import (
	"fmt"
	"time"
)

// Bill is an immutable value object representing a purchase receipt.
type Bill struct {
	ID              string
	Items           map[string]int64            // productID -> quantity
	TotalAmount     int64
	AmountReceived  int64
	ChangeBreakdown map[Denominations]int64     // denomination -> quantity
	AmountReturned  int64
	CreatedAt       time.Time
}

func (b Bill) String() string {
	return fmt.Sprintf(
		"Bill[%s] Total: ₹%d | Paid: ₹%d | Change: ₹%d",
		b.ID, b.TotalAmount, b.AmountReceived, b.AmountReturned,
	)
}

var billCounter int

func generateBillID() string {
	billCounter++
	return fmt.Sprintf("B-%04d", billCounter)
}
