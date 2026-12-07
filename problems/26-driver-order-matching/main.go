package main

import (
	"fmt"
	"sync"
)

func main() {
	svc := NewMatchingService(
		[]MatchRule{
			AvailableRule{},
			VIPRatingRule{MinRating: 4.5},
			DistanceRule{MaxKm: 10},
		},
		NearestFirst{},
	)

	// drivers around Koramangala; ratings vary
	mk := func(rating float64, lat, lng float64) *Driver {
		d, _ := svc.RegisterDriver(rating, Location{lat, lng})
		return d
	}
	// all ~equal distance from pickup; ratings differentiate
	dLow := mk(4.2, 12.935, 77.624) // fails VIP rule — never claimed in demo
	_ = dLow
	_ = mk(4.6, 12.935, 77.624) // claimed by race demo below
	dTop := mk(4.9, 12.935, 77.624)
	_ = dTop // looked up dynamically in prints below

	pickup := Location{12.9352, 77.6245}
	drop := Location{12.9784, 77.6408}

	// 1. VIP order: rating rule filters dLow (4.2 < 4.5); dTop (4.9) beats dMid on rating tiebreak
	vip, _ := svc.PlaceOrder(true, pickup, drop)
	vd, _ := svc.getDriver(vip.DriverID)
	fmt.Printf("VIP order %d -> driver %d (rating %.1f)\n", vip.ID, vip.DriverID, vd.Rating)

	// 2. Non-VIP: dLow now eligible (nearest/rating among remaining)
	nonVIP, _ := svc.PlaceOrder(false, pickup, drop)
	nd, _ := svc.getDriver(nonVIP.DriverID)
	fmt.Printf("non-VIP order %d -> driver %d (rating %.1f) — rating tiebreak beat the 4.2 driver\n", nonVIP.ID, nonVIP.DriverID, nd.Rating)

	// 3. All three busy -> PENDING
	o3, err := svc.PlaceOrder(true, pickup, drop)
	fmt.Println("order", o3.ID, "->", err, "| pending:", svc.PendingCount())

	// 4. Complete order 1 -> frees dTop (4.9, VIP-eligible) -> pending VIP gets it
	svc.CompleteOrder(vip.ID)
	got, _ := svc.GetOrder(o3.ID)
	fmt.Printf("after completion, pending VIP order %d -> driver %d, status %d\n", o3.ID, got.DriverID, got.Status)
	fmt.Println("pending now:", svc.PendingCount())

	// 5. Double-complete rejected
	if err := svc.CompleteOrder(vip.ID); err != nil {
		fmt.Println("double complete:", err)
	}

	// 6. Race: 10 VIP orders, 3 eligible drivers (only dMid, dTop free again scenario reset)
	var wg sync.WaitGroup
	assigned, queued := 0, 0
	var mu sync.Mutex
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			o, err := svc.PlaceOrder(true, pickup, drop)
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				queued++
			} else if o.Status == OrderAssigned {
				assigned++
			}
		}()
	}
	wg.Wait()
	fmt.Printf("race: %d assigned, %d pending (only free driver was 4.6-rated)\n", assigned, queued)
}
