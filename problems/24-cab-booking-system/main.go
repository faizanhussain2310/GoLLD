package main

import (
	"fmt"
	"sync"
)

// Bengaluru grid: ~1.1km per 0.01 lat, ~1.0km per 0.01 lng. Keeping
// coordinates tiny makes distances readable.
func main() {
	cbs := NewCabBookingSystem(StandardFare{Base: 50, PerKm: 12})

	// riders
	rider1 := cbs.RegisterRider("Faizan")
	rider2 := cbs.RegisterRider("Aarav")

	// drivers
	m := cbs.Matching()
	d1 := m.RegisterDriver("Ravi", "SEDAN", "KA-01-1234")
	d2 := m.RegisterDriver("Kiran", "MINI", "KA-05-5678")
	d3 := m.RegisterDriver("Sita", "SUV", "KA-03-9999")

	for _, id := range []int{d1.ID, d2.ID, d3.ID} {
		m.SetOnline(id)
	}
	m.UpdateLocation(d1.ID, Location{12.96, 77.60}) // ~0.4 km from pickup
	m.UpdateLocation(d2.ID, Location{12.97, 77.61}) // ~0.4 km too
	m.UpdateLocation(d3.ID, Location{13.40, 77.70}) // ~50 km away — out of radius

	pickup := Location{12.9611, 77.6050}
	drop := Location{12.9890, 77.6300} // ~4 km ride

	// 1. Two riders race for the same 2 nearby drivers.
	// One driver goes to each rider; no double-assignment.
	var wg sync.WaitGroup
	rides := make([]*Ride, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			rides[i], _ = cbs.RequestRide([]int{rider1.ID, rider2.ID}[i], pickup, drop)
		}(i)
	}
	wg.Wait()
	for _, r := range rides {
		fmt.Printf("ride %d: rider=%d driver=%d status=%d\n", r.ID, r.RiderID, r.DriverID, r.Status)
	}

	// 2. Nobody left nearby → third request fails
	rider3 := cbs.RegisterRider("Chirag")
	if _, err := cbs.RequestRide(rider3.ID, pickup, drop); err != nil {
		fmt.Println("third rider:", err)
	}

	// 3. Complete both rides; drivers become available again
	for _, r := range rides {
		v, _ := cbs.CompleteRide(r.ID)
		fmt.Printf("ride %d completed: fare ₹%.2f\n", v.ID, v.Fare)
	}
	if _, err := cbs.RequestRide(rider3.ID, pickup, drop); err == nil {
		fmt.Println("third rider now gets a cab after completions")
	}

	// 4. Cancel path
	r, _ := cbs.RequestRide(rider1.ID, pickup, drop)
	cbs.CancelRide(r.ID)

	// 5. Invalid transition: cancel an already-cancelled ride
	if err := cbs.CancelRide(r.ID); err != nil {
		fmt.Println("double cancel:", err)
	}

	fmt.Printf("rider %d history: %d rides\n", rider1.ID, len(cbs.RideHistory(rider1.ID)))

	// 6. Race: 20 riders hit 2 available drivers
	var wg2 sync.WaitGroup
	var mu sync.Mutex
	got, failed := 0, 0
	for i := 0; i < 20; i++ {
		wg2.Add(1)
		go func() {
			defer wg2.Done()
			ri := cbs.RegisterRider(fmt.Sprintf("racer-%d", i))
			_, err := cbs.RequestRide(ri.ID, pickup, drop)
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				failed++
			} else {
				got++
			}
		}()
	}
	wg2.Wait()
	fmt.Printf("race: %d booked, %d got ErrNoDriversNearby\n", got, failed)
}
