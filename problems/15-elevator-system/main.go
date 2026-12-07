package main

import (
	"fmt"
	"time"
)

func main() {
	system := NewElevatorSystem()

	// Add 3 elevators, capacity = 5 queued requests each
	e1 := system.AddElevator(5)
	e2 := system.AddElevator(5)
	e3 := system.AddElevator(5)
	fmt.Printf("System ready. Elevators: %d, %d, %d\n\n", e1, e2, e3)

	// ── Happy path: concurrent requests ──────────────────────────────────────
	requests := [][2]int{
		{1, 7},  // person on floor 1 wants floor 7
		{3, 10}, // person on floor 3 wants floor 10
		{8, 2},  // person on floor 8 wants floor 2
		{5, 1},  // person on floor 5 wants floor 1
	}

	for _, r := range requests {
		if err := system.MakeRequest(r[0], r[1]); err != nil {
			fmt.Printf("Request %d→%d failed: %v\n", r[0], r[1], err)
		}
	}

	// ── Status snapshot mid-run ───────────────────────────────────────────────
	time.Sleep(1 * time.Second)
	fmt.Println("\n── Status after 1s ──")
	printStatuses(system, e1, e2, e3)

	// ── Error path: unknown elevator ─────────────────────────────────────────
	_, err := system.GetElevatorStatus(99)
	fmt.Printf("\nGetElevatorStatus(99): %v\n", err) // expect: elevator not found

	// ── Wait for all requests to finish ──────────────────────────────────────
	time.Sleep(15 * time.Second)
	fmt.Println("\n── Final status ──")
	printStatuses(system, e1, e2, e3)
}

func printStatuses(system ElevatorSystem, ids ...int64) {
	for _, id := range ids {
		s, err := system.GetElevatorStatus(id)
		if err != nil {
			fmt.Printf("  Elevator %d: error — %v\n", id, err)
			continue
		}
		fmt.Printf("  Elevator %d: floor=%-3d direction=%s\n", s.ID, s.CurrentFloor, s.Direction)
	}
}
