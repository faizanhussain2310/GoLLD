package main

import (
	"fmt"
	"sync"
)

func newCoach(id, typ string, seats int) *Coach {
	c := &Coach{ID: id, Type: typ}
	for i := 1; i <= seats; i++ {
		c.Seats = append(c.Seats, &Seat{Number: i})
	}
	return c
}

func main() {
	sys := NewBookingSystem()
	sys.AddTrain(&Train{
		Number: 12951, Name: "Rajdhani",
		Route:   []Station{{"NDLS", "New Delhi"}, {"AGC", "Agra"}, {"BCT", "Mumbai"}},
		Coaches: []*Coach{newCoach("A1", "3A", 3)}, // only 3 seats: easy to fill
	})

	fmt.Println("Search NDLS->BCT:", len(sys.SearchTrains("NDLS", "BCT")), "train(s)")
	date := "2026-11-01"

	// 1. Sequential: fill 3 seats, 4th and 5th get waitlisted
	var ids []int
	for u := 1; u <= 5; u++ {
		b, _ := sys.BookTicket(u, 12951, date, "3A")
		ids = append(ids, b.ID)
		fmt.Printf("user %d -> booking %d %s seat %s-%d\n", u, b.ID, b.Status, b.CoachID, b.SeatNo)
	}

	// 2. Cancel a confirmed booking -> first waitlisted is promoted
	fmt.Println("\ncancel booking", ids[0])
	sys.CancelTicket(ids[0])
	for _, id := range ids {
		b, _ := sys.GetBooking(id)
		fmt.Printf("  booking %d: %s %s-%d\n", b.ID, b.Status, b.CoachID, b.SeatNo)
	}

	// 3. Concurrency: 50 goroutines race for a fresh date with 3 seats
	date2 := "2026-11-02"
	var wg sync.WaitGroup
	results := make([]*Booking, 50)
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			results[i], _ = sys.BookTicket(100+i, 12951, date2, "3A")
		}(i)
	}
	wg.Wait()

	confirmed, waitlisted := 0, 0
	seen := map[string]bool{}
	for _, b := range results {
		if b.Status == StatusConfirmed {
			confirmed++
			key := fmt.Sprintf("%s-%d", b.CoachID, b.SeatNo)
			if seen[key] {
				panic("DOUBLE BOOKING " + key)
			}
			seen[key] = true
		} else {
			waitlisted++
		}
	}
	fmt.Printf("\nrace: %d confirmed, %d waitlisted, no double-booking\n", confirmed, waitlisted)
}
