# Go Architecture for LLD

## The Core Shift

Go is not Java. The biggest interview mistake is writing Java-style layers in Go.

| Java Habit | Go Equivalent |
|---|---|
| Service class | Methods on the struct itself |
| Repository pattern | Plain map with a mutex |
| Interface for everything | Interface only for strategy/testability |
| Package by layer (controller/service/repo) | Package by domain |
| Getters/setters | Unexported fields, accessed via meaningful methods |

---

## Struct Owns Its Behaviour

```go
// Wrong — Java style
type ParkingLotService struct{}
func (s *ParkingLotService) Park(lot *ParkingLot, v Vehicle) {}

// Right — Go style
func (pl *ParkingLot) Park(v Vehicle) (*Ticket, error) {}
```

---

## Receivers

- **Pointer receiver** — any method that mutates state. Default choice.
- **Value receiver** — only for immutable value objects (Ticket, Receipt) where copying is intentional.

When in doubt: pointer receiver.

---

## Concurrency Rules

```go
type TopicManager struct {
    topics map[string]*Topic
    mu     sync.RWMutex   // RWMutex when reads >> writes
}

// Read → RLock
func (tm *TopicManager) GetTopic(name string) (*Topic, error) {
    tm.mu.RLock()
    defer tm.mu.RUnlock()
    ...
}

// Write → Lock
func (tm *TopicManager) AddTopic(name string) error {
    tm.mu.Lock()
    defer tm.mu.Unlock()
    ...
}
```

Use `sync.RWMutex` when the struct is read far more than written. Use `sync.Mutex` otherwise.

---

## Interfaces — Only When Needed

Use interfaces for:
- **Strategy pattern** — `PricingStrategy`, `AllocationStrategy`
- **Testability** — inject a fake clock, fake store

Do not create an interface for a type that only has one implementation. That is Java habit, not Go.

Always add the compile-time check:
```go
var _ ParkingLot = (*ParkingLotImpl)(nil)
```

---

## Errors

```go
// errors.go — always a var block, never inline
var (
    ErrLotFull       = errors.New("lot full")
    ErrTicketInvalid = errors.New("ticket invalid")
)

// Caller checks with errors.Is, never string comparison
if errors.Is(err, ErrLotFull) { ... }
```

---

## Constructor Pattern

```go
// Functional options — use when there are optional fields
type Option func(*ParkingLot)

func WithPricing(p PricingStrategy) Option {
    return func(pl *ParkingLot) { pl.pricing = p }
}

func NewParkingLot(name string, opts ...Option) *ParkingLot {
    pl := &ParkingLot{name: name, pricing: &HourlyRate{}}
    for _, opt := range opts { opt(pl) }
    return pl
}
```

---

## Anti-Patterns to Avoid

| Anti-Pattern | Fix |
|---|---|
| Value receiver on mutating method | Pointer receiver |
| Global mutable state without mutex | Embed mutex in the struct |
| Returning internal `map` or `[]*T` from query | Return a copy or value slice |
| `panic` for domain errors | Return `error` |
| `fmt.Errorf("not found")` inline | `var ErrNotFound = errors.New(...)` |
