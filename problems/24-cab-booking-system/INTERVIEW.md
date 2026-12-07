# Cab Booking LLD — Online Round (60 min)

## 0–5 min: ASK
1. "Uber-style on-demand, or Zoomcar-style reservation?" → on-demand
2. "In-memory single instance?"

Assume: system picks driver, 1 active ride/driver, fare = (base + perKm×dist) × surge.
Cut: pooling, scheduled rides, GPS pipeline, ratings.

## 5–15 min: TYPE entities + state machine
```go
// REQUESTED → ONGOING → COMPLETED | CANCELLED
type RideStatus int
type DriverStatus int // OFFLINE / AVAILABLE / ON_RIDE

type Driver struct {
    ID int; Cab Cab; Status DriverStatus; Location Location
}
type Ride struct {
    ID, RiderID, DriverID int
    Status RideStatus; Pickup, Drop Location
    DistanceKm, Fare float64
}
```
Say: "Driver.Status is THE invariant — every bug here is assigning an on-ride driver."

## 15–35 min: TYPE the 3 functions that decide the round

**claim (check-and-set):**
```go
func claim(d *Driver) error {
    d.mu.Lock(); defer d.mu.Unlock()
    if d.Status != Available { return ErrDriverUnavailable }
    d.Status = OnRide
    return nil
}
```
Say: two riders race → one wins, loser retries next-nearest.
DB version: `UPDATE drivers SET status='ON_RIDE' WHERE id=? AND status='AVAILABLE'`.

**findNearby:**
```go
// baseline: scan available drivers within radius, nearest first
// scale: geohash cells or quadtree
func findNearby(pickup Location, radius float64) []*Driver
```

**RequestRide:**
```go
for _, d := range findNearby(pickup, 5.0) {
    if claim(d) == nil { return newRide(rider, d) }
}
return ErrNoDriversNearby
```

## 35–45 min: TYPE fare, TALK concurrency
```go
type FareCalculator interface{ Calculate(km float64) float64 }
type StandardFare struct{ Base, PerKm float64 }      // base + perKm*km
type SurgedFare struct{ Inner FareCalculator; Mult float64 } // wraps any fare
```
Say: registry lock guards map only; per-driver lock is the claim; location updates
never block bookings; retries need idempotency key; driver-offline → reaper cancels stuck ride.

## 45–55 min: TYPE HLD
```
Rider App / Driver App
   → API Gateway → Matching svc (stateless)
       → Location store: Redis GEO (hot, disposable)
       → Rides DB (truth, CAS claim)
   → Kafka ride.completed → fare/receipt/notification consumers
```

## Don't
- Don't design car-rental (no date ranges — this is NOW-matching)
- No global lock across matching
- Driver double-claim = instant reject if unmentioned
- Never go silent >30s while typing
