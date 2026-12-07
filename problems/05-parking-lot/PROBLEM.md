# Problem 5: Parking Lot System

**Difficulty:** ⭐⭐⭐⭐
**Estimated time:** 2–3 hours

---

## Context

The classic LLD interview problem. The twist for you: **real concurrency**. Multiple entry/exit gates operate in parallel. Slot allocation and fee calculation must be thread-safe. This problem tests your OOP modeling, interface design, and concurrency control **at the right granularity** — too coarse a lock and gates serialize; too fine-grained and you get races.

---

## Functional Requirements

1. **Entities:**
   - `ParkingLot` — has multiple `Floor`s.
   - `Floor` — has many `Slot`s.
   - `Slot` — has a type (`Compact`, `Large`, `Handicapped`, `Motorcycle`, `EV` for EVs with chargers).
   - `Vehicle` — has a license plate, type, and for EVs, a flag.
   - `Ticket` — issued on entry, surrendered on exit. Carries slot ID, entry time, vehicle info.
   - `Gate` — `EntryGate` issues tickets; `ExitGate` processes payment and releases the slot.

2. **Operations:**
   ```go
   type ParkingLot interface {
       Park(vehicle Vehicle) (*Ticket, error)           // called by EntryGate
       Leave(ticketID string) (*Receipt, error)         // called by ExitGate
       Availability() map[SlotType]int                  // remaining slots by type
       Close() error
   }
   ```

3. **Slot allocation rules:**
   - Motorcycles → Motorcycle slots only.
   - Compact cars → Compact slots, or Large if no compact available.
   - Large cars (SUV) → Large slots only.
   - Handicapped → Handicapped slots (priority) or fallback to compatible.
   - EVs → EV slots only (needs charger).
   - **First-available strategy by default**; pluggable `AllocationStrategy` interface.

4. **Pricing:**
   - Pluggable `PricingStrategy`:
     - `HourlyRate` — $X per hour rounded up.
     - `TieredRate` — first hour $X, each additional hour $Y.
     - `FlatRate` — $X regardless of duration.
   - Different rates per slot type possible.

5. **Ticket lifecycle:**
   - Unique `ticketID` (UUID).
   - Entry timestamp captured on `Park`.
   - `Receipt` on exit has duration, fee, payment method.

6. **Multiple gates operate concurrently.** N entry gates, M exit gates, all calling `Park`/`Leave` in parallel.

7. **Persistence (in-memory):** No DB. Everything in structs/maps.

## Non-Functional Requirements

- **Thread-safe.** Concurrent `Park`/`Leave` from any number of goroutines.
- **Correctness over speed, but no dumb global lock.** One mutex for the whole lot means gates can't operate in parallel — bad design.
- **Graceful degradation under full load.** `Park` on a full lot returns `ErrLotFull`, not a panic or hang.
- **Clean shutdown.** `Close()` stops any background goroutines (e.g., a daily stats aggregator, if you add one).

## Concurrency Expectations

This is where most candidates fail. Think carefully:

- **Per-floor lock?** Park on floor 1 and floor 3 in parallel. Good.
- **Per-slot state with atomic bool?** Sounds clever, but allocation requires *finding* a free slot — an atomic scan is a CAS loop. Do-able but complex.
- **Slot pool per type** (a free-list / channel of available slot IDs)? Channels elegantly give you "wait for next free slot" semantics if you ever wanted blocking `Park`. For non-blocking, a slice + mutex is simpler.
- **Ticket store:** `map[string]*Ticket` guarded by `sync.RWMutex` — lookups on Leave are read-heavy once tickets exist.

Recommended layering:
```
ParkingLot (public API, coordinates)
  └── Floor[] (each with its own slot pool + mutex)
        └── Slot (immutable metadata; state held in floor's pool)
  └── ticketStore (map[id]*Ticket, RWMutex)
```

- **Never hold two locks at once** unless you have a strict ordering. Most operations only need one.
- **Allocation should be O(1) amortized**, not O(slots). Maintain free-lists per slot type per floor.

## Suggested Interfaces

```go
type SlotType int
const (
    Motorcycle SlotType = iota
    Compact
    Large
    Handicapped
    EV
)

type Vehicle struct {
    LicensePlate string
    Type         VehicleType
    IsEV         bool
    IsHandicapped bool
}

type Ticket struct {
    ID         string
    VehicleID  string
    SlotID     string
    FloorID    string
    EnteredAt  time.Time
}

type Receipt struct {
    TicketID string
    EnteredAt time.Time
    ExitedAt  time.Time
    Duration  time.Duration
    Amount    float64
}

type AllocationStrategy interface {
    FindSlot(floors []*Floor, v Vehicle) (floorID, slotID string, err error)
}

type PricingStrategy interface {
    Calculate(entry, exit time.Time, slotType SlotType) float64
}
```

## Edge Cases

1. Two cars arrive at two gates simultaneously, one slot left — exactly one gets it. The other gets `ErrLotFull`. No double-allocation.
2. Leave with an invalid/already-used ticket — `ErrTicketInvalid`.
3. Leave with a ticket for a slot that was (bug) never allocated — detect inconsistency.
4. Park a vehicle whose plate is already parked (has an active ticket) — reject with `ErrAlreadyParked` or allow? (Document and defend your choice.)
5. EV requesting a regular slot because EV slots are full — reject (chargers required) or allow without charging? Document.
6. Handicapped slot fallback to compact when full — make this explicit.
7. Pricing across midnight / DST — use `time.Duration`, not calendar math.
8. Gate concurrency: 1000 cars arrive in 1 second. No deadlock, no lost slots.

## Deliverables

```
solution/
├── go.mod
├── lot.go                   // ParkingLot
├── floor.go                 // Floor + slot pool
├── slot.go                  // Slot, SlotType
├── vehicle.go
├── ticket.go
├── gate.go                  // EntryGate, ExitGate (thin wrappers over lot)
├── allocation.go            // Strategy interface + default impl
├── pricing.go               // Strategy interface + 3 impls
├── errors.go                // sentinel errors
├── lot_test.go              // unit tests per component
├── lot_concurrent_test.go   // race tests: 1000 goroutines parking
├── bench_test.go
└── README.md                // class diagram, concurrency design, tradeoffs
```

## Best Practices to Apply

- **Strategy pattern** via Go interfaces — not inheritance.
- **Constructor with functional options:**
  ```go
  lot := NewParkingLot(
      WithFloors(floorConfigs),
      WithPricing(NewHourlyRate(2.0)),
      WithAllocation(NewNearestFirst()),
  )
  ```
- **Sentinel errors** for expected cases (`ErrLotFull`, `ErrTicketInvalid`). Check with `errors.Is`.
- **Floor owns its slot pool.** Outer lot asks floor "got a compact slot?" — floor locks itself briefly, returns.
- **Ticket IDs are UUIDs** (`github.com/google/uuid`) — collision-free, no counter races.
- **Receipts are immutable value types.** Return by value.
- **Return copies of slices/maps from getters** (`Availability()` returns a new map, not the internal one).

## Anti-Patterns to Avoid

- ❌ Single `sync.Mutex` on `ParkingLot` covering everything. Gates serialize. Bad.
- ❌ Slot state (`occupied bool`) without synchronization. Race city.
- ❌ Inheritance-style "class hierarchy" (Go has no inheritance) — use composition + interfaces.
- ❌ Passing `*ParkingLot` to `Vehicle`, `Ticket`, etc. — circular coupling. Data types should not know the lot.
- ❌ Global `var lot = &ParkingLot{}`. Inject.
- ❌ Calculating fee inside `Leave` while holding the slot lock. Release lock, then compute. Pricing is pure.
- ❌ Using `time.Now()` directly in `Park`/`Leave` — inject a `Clock` interface for testability.
- ❌ `if ticketID == "" { ... }` for validation scattered everywhere — centralize in a `validateTicket` helper.

## Stretch Goals

- **Reservation system** — pre-book a slot for a future time window.
- **Dynamic pricing** — surge multiplier when occupancy > 80%.
- **Multi-lot chain** — multiple lots, route the vehicle to the nearest available one.
- **Event stream** — emit events (`VehicleParked`, `VehicleLeft`) to an observer interface. Test with a mock observer.
- **Persistence hook** — `Store` interface so tickets can be written to disk (not implemented — just the interface).

## Self-Review Checklist

- [ ] Class diagram in README (ASCII or Mermaid)
- [ ] `go test -race ./...` with concurrent park/leave — passes
- [ ] No goroutine leaks
- [ ] Stress test: 10 floors × 100 slots × 1000 goroutines — no double allocation, counts add up
- [ ] Pricing strategy is swappable and unit-tested in isolation
- [ ] Allocation strategy is swappable and unit-tested in isolation
- [ ] Errors are sentinel, checkable with `errors.Is`
- [ ] No circular imports, no package-level mutable state
- [ ] Clean `Close()` (if you have background work)
- [ ] README explains your concurrency granularity choice and why

---

## Interview Framing

When you present this, structure it as:

1. **Clarifying questions asked** (list 5–10 you considered)
2. **Core entities + relationships** (diagram)
3. **Interfaces** (public API)
4. **Concurrency strategy** (where are the locks, at what granularity, why)
5. **Walk through `Park` end-to-end** (lock order, failure modes)
6. **Walk through `Leave` end-to-end**
7. **What would change at 10× scale** (multi-node, DB, queue)
8. **What you didn't build and why**

This is what a strong 1-YOE candidate does. Nail this problem and you'll crush most LLD rounds.
