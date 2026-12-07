# Driver-Order Matching — Online LLD Round (1 YOE)

## 0–5 min: ASK
1. "Fix the matching rules with me — my defaults: VIP needs rating ≥ 4.5,
   everyone gets nearest eligible driver, rating breaks distance ties."
2. "If no driver matches, does the order queue or fail?" → queue as PENDING

## 5–15 min: TYPE entities
```go
type Order struct {
    ID string; IsVIP bool
    Pickup, Drop Location
    Status OrderStatus // PENDING / ASSIGNED / COMPLETED / CANCELLED
    DriverID int
}
type Driver struct {
    ID int; Rating float64
    Status DriverStatus // OFFLINE / AVAILABLE / ON_ORDER
    Location Location
}
```

## 15–35 min: TYPE the matching core (the graded part)

**Rule = predicate; rules compose with AND:**
```go
type MatchRule interface{ Eligible(d *Driver, o *Order) bool }

type VIPRatingRule struct{}              // VIP order → driver rating >= 4.5
func (VIPRatingRule) Eligible(d *Driver, o *Order) bool {
    return !o.IsVIP || d.Rating >= 4.5
}
type AvailableRule struct{}             // driver must be AVAILABLE
type DistanceRule struct{ MaxKm float64 }
```
Say: "new constraint = new rule struct, the service never changes — that's
the whole answer to 'what if we add vehicle type tomorrow'."

**Strategy = how to rank eligible drivers:**
```go
type MatchStrategy interface{ Pick(cands []*Driver, o *Order) *Driver }
// NearestFirst — sort by distance, tiebreak by rating
```

**The claim (atomic check-and-set, same as cab booking):**
```go
func claim(d *Driver) error {
    d.mu.Lock(); defer d.mu.Unlock()
    if d.Status != Available { return ErrDriverUnavailable }
    d.Status = OnOrder
    return nil
}
```

**Assign loop — rule filter → strategy rank → claim, retry next on contention:**
```go
func (s *Service) PlaceOrder(o *Order) (*Driver, error) {
    cands := s.eligible(o)          // all rules pass
    for _, d := range s.strategy.Pick(cands, o) {  // ranked order
        if claim(d) == nil { return d, nil }
    }
    s.pending = append(s.pending, o) // no taker → PENDING
    return nil, ErrNoEligibleDriver
}
```

**Free-and-rematch on completion:**
```go
func (s *Service) CompleteOrder(id) error {
    // release driver, then retry PENDING orders (VIP first)
}
```

## 35–45 min: TALK concurrency
- Per-driver lock for claim; service RWMutex for maps only
- Re-match on completion reuses the same claim discipline — no polling
- PENDING queue: FIFO with VIP priority (two queues or priority queue)

## 45–55 min: HLD (only if asked)
```
Order API → Matching svc (stateless) → Driver store (Redis GEO + rating)
                                  → Orders DB (truth)
   completion event → re-match PENDING queue
```
At scale the claim = conditional UPDATE on driver row.

## Don't
- Don't hardcode VIP logic inside PlaceOrder — that's the trap this round tests
- No global lock across matching
- Don't poll PENDING orders — re-match on driver-free event
- Don't forget: what if the best driver is claimed mid-match? (retry next)
