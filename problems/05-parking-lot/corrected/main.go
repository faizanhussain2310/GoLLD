package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

func main() {
	// Seed random for IDs
	rand.Seed(time.Now().UnixNano())

	// Build a small parking lot manually for demonstration
	lot := NewParkingLot(
		"Mall Parking",
		WithFloors([]*Floor{
			NewFloor("F1", []*Slot{
				{ID: "C1", Type: CompactSlot},
				{ID: "C2", Type: CompactSlot},
				{ID: "M1", Type: MotorcycleSlot},
				{ID: "E1", Type: EVSlot},
				{ID: "L1", Type: LargeSlot},
			}),
			NewFloor("F2", []*Slot{
				{ID: "C3", Type: CompactSlot},
				{ID: "C4", Type: CompactSlot},
				{ID: "H1", Type: HandicappedSlot},
				{ID: "L2", Type: LargeSlot},
			}),
		}),
		WithPricing(&HourlyRate{Rate: 2.5}),
	)

	fmt.Println("=== Parking Lot LLD Demo ===")
	fmt.Println("Initial Availability:")
	printAvailability(lot.Availability())

	// Park a few vehicles
	vehicles := []Vehicle{
		{LicensePlate: "KA-01-1234", Type: Car},
		{LicensePlate: "MH-02-5678", Type: Motorcycle},
		{LicensePlate: "DL-03-9999", Type: Car, IsEV: true},
		{LicensePlate: "TN-04-1111", Type: Car},
		{LicensePlate: "GJ-05-2222", Type: Truck},
		{LicensePlate: "WB-06-3333", Type: Car, IsHandicapped: true},
	}

	var tickets []Ticket
	for _, v := range vehicles {
		ticket, err := lot.Park(v)
		if err != nil {
			fmt.Printf("Failed to park %s: %v\n", v.LicensePlate, err)
			continue
		}
		fmt.Printf("Parked %-15s → %s\n", v.LicensePlate, ticket.ID)
		tickets = append(tickets, *ticket)
	}

	fmt.Println("\nAvailability After Parking:")
	printAvailability(lot.Availability())

	// Test double-parking prevention
	fmt.Println("\n--- Attempting double-park ---")
	_, err := lot.Park(Vehicle{LicensePlate: "KA-01-1234", Type: Car})
	fmt.Printf("Double-park result: %v\n", err)

	// Simulate concurrent entry
	fmt.Println("\n--- Concurrent Parking Test ---")
	var wg sync.WaitGroup
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			v := Vehicle{LicensePlate: fmt.Sprintf("CON-%d", idx), Type: Car}
			ticket, err := lot.Park(v)
			if err != nil {
				fmt.Printf("Concurrent %d: %v\n", idx, err)
				return
			}
			fmt.Printf("Concurrent %d parked → %s\n", idx, ticket.ID)
		}(i)
	}
	wg.Wait()

	fmt.Println("\nAvailability After Concurrent Parking:")
	printAvailability(lot.Availability())

	// Leave and generate receipts
	fmt.Println("\n--- Vehicle Exits ---")
	for _, t := range tickets {
		receipt, err := lot.Leave(t.ID)
		if err != nil {
			fmt.Printf("Failed to leave with %s: %v\n", t.ID, err)
			continue
		}
		fmt.Printf("%-15s left → %s\n", t.Vehicle.LicensePlate, receipt)
	}

	fmt.Println("\nFinal Availability:")
	printAvailability(lot.Availability())
}

func printAvailability(avail map[SlotType]int) {
	typeNames := map[SlotType]string{
		MotorcycleSlot:  "Motorcycle",
		CompactSlot:     "Compact   ",
		LargeSlot:       "Large     ",
		HandicappedSlot: "Handicapped",
		EVSlot:          "EV        ",
	}
	for t, name := range typeNames {
		fmt.Printf("  %s: %d\n", name, avail[t])
	}
}
