# SOLID Principles Checklist for LLD

## Quick Reference

| Principle | Go Importance | Parking Lot Application |
|-----------|--------------|------------------------|
| **S**ingle Responsibility | Critical | Floor manages slots, Lot manages tickets |
| **O**pen/Closed | Medium | PricingStrategy interface |
| **L**iskov Substitution | N/A | Go uses composition, not inheritance |
| **I**nterface Segregation | Medium | Small strategy interfaces |
| **D**ependency Inversion | Medium | Inject strategies, not concrete types |

---

## Single Responsibility (S)

**What it means:** A struct/function should do ONE thing.

**In corrected code:**
- `ParkingLot` orchestrates Park/Leave
- `Floor` manages slot allocation
- `PricingStrategy` calculates fees

**In your original code (violation):**
```go
// ParkingLotService did CRUD + allocation + validation
type ParkingLotService struct {
    repository *ParkingLotRepository
}
// Methods: CreateParkingLot, DeleteParkingLot, GetParkingLot,
//          AddParkingLevel, RemoveParkingLevel, GetValidParkingSpot
```

**Fix:** One struct owns one responsibility.

---

## Open/Closed (O)

**What it means:** Open for extension, closed for modification.

**In corrected code:**
```go
type PricingStrategy interface {
    Calculate(entry, exit time.Time) float64
}

// Add HourlyRate without modifying ParkingLot
type HourlyRate struct{ Rate float64 }
```

**In your original code (violation):**
```go
// Hardcoded pricing - cannot extend without modifying
type FeesGenerator struct {
    StaticRate float64
    HourlyRate float64
}
func (fg *FeesGenerator) CalculateFees(startTime, endTime time.Time) float64 {
    duration := endTime.Sub(startTime).Hours()
    return fg.StaticRate + fg.HourlyRate*duration  // Only one formula
}
```

**Fix:** Extract interface, implement new types without modifying core.

---

## Interface Segregation (I)

**What it means:** Clients shouldn't depend on methods they don't use.

**In corrected code:**
```go
// Small, focused interfaces
type PricingStrategy interface {
    Calculate(entry, exit time.Time) float64
}

type AllocationStrategy interface {
    FindSlot(lot *ParkingLot, v Vehicle) (*Slot, error)
}
```

**Anti-pattern (avoid):**
```go
// God interface - forces clients to implement everything
type ParkingSystem interface {
    Park(vehicle Vehicle) (*Ticket, error)
    Leave(ticketID string) (*Receipt, error)
    AddFloor(floor *Floor) error
    RemoveFloor(floorID string) error
    GetAvailability() map[SlotType]int
    SetPricing(strategy PricingStrategy)
    // ... 15 more methods
}
```

---

## Dependency Inversion (D)

**What it means:** Depend on abstractions, not concretions.

**In corrected code:**
```go
type ParkingLot struct {
    pricing   PricingStrategy    // Interface, not HourlyRate
    allocator AllocationStrategy // Interface, not FirstAvailable
}
```

**In your original code (violation):**
```go
type EntryController struct {
    parkingLotService *parkingLot.ParkingLotService  // Concrete type
    // ... 6 more concrete dependencies
}
```

**Fix:** Accept interfaces in constructors, pass concrete implementations.

---

## Interview Tip

When asked "Did you follow SOLID?", answer:

```
"I applied SRP by separating concerns: Floor handles slots,
ParkingLot handles tickets. For OCP, I used PricingStrategy
interface so new pricing models can be added without modifying
the core. DIP via dependency injection of strategies."
```

That's 3 sentences. Move on.
