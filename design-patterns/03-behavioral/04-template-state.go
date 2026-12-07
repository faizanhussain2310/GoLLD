// =============================================================================
// BEHAVIORAL PATTERN 5: TEMPLATE METHOD
// BEHAVIORAL PATTERN 6: STATE
// =============================================================================
//
// TEMPLATE METHOD:
//   Classic: Define the skeleton of an algorithm in a base class, deferring
//   some steps to subclasses.
//
//   Go adaptation: Go has no inheritance, so "base class with virtual methods"
//   becomes either:
//   A) Embedding a struct that holds hook functions (functional hooks)
//   B) An interface for the variable parts, a function for the fixed skeleton
//
// STATE:
//   Classic: Allow an object to alter its behavior when its internal state changes.
//   The object will appear to change its class.
//
//   Go adaptation: One interface per state machine. Each state is a struct
//   implementing that interface. The context holds the current state and
//   delegates to it. Clean, no giant switch statement.
//
// =============================================================================

package behavioral

import "fmt"

// =============================================================================
// TEMPLATE METHOD
// =============================================================================

// ─────────────────────────────────────────────────────────────────────────────
// Approach A: Interface-based (variable parts as interface methods)
// ─────────────────────────────────────────────────────────────────────────────

// DataProcessor defines the skeleton algorithm.
// The fixed steps are implemented here; variable steps are in the interface.
type DataProcessor interface {
	// Variable steps — subclasses override these
	ReadData() ([]byte, error)
	ProcessData(data []byte) ([]byte, error)
	WriteData(data []byte) error

	// Optional hooks — provide default no-op implementation
	OnStart()
	OnComplete(bytesWritten int)
	OnError(err error)
}

// RunPipeline is the "template method" — the fixed skeleton.
// It calls the variable steps in order.
func RunPipeline(p DataProcessor) error {
	p.OnStart()

	data, err := p.ReadData()
	if err != nil {
		p.OnError(fmt.Errorf("read: %w", err))
		return err
	}

	processed, err := p.ProcessData(data)
	if err != nil {
		p.OnError(fmt.Errorf("process: %w", err))
		return err
	}

	if err := p.WriteData(processed); err != nil {
		p.OnError(fmt.Errorf("write: %w", err))
		return err
	}

	p.OnComplete(len(processed))
	return nil
}

// BaseProcessor provides default no-op hooks — concrete types embed this.
// This is how Go approximates an abstract base class with default implementations.
type BaseProcessor struct{}

func (b *BaseProcessor) OnStart()          { /* no-op */ }
func (b *BaseProcessor) OnComplete(n int)  { fmt.Printf("pipeline complete: %d bytes\n", n) }
func (b *BaseProcessor) OnError(err error) { fmt.Printf("pipeline error: %v\n", err) }

// Concrete processor: CSV to JSON
type CSVToJSONProcessor struct {
	BaseProcessor // embeds default hooks
	inputFile     string
	outputFile    string
}

func (p *CSVToJSONProcessor) OnStart() {
	fmt.Printf("CSVToJSON: processing %s → %s\n", p.inputFile, p.outputFile)
}

func (p *CSVToJSONProcessor) ReadData() ([]byte, error) {
	// Simulate reading CSV
	return []byte("id,name\n1,Alice\n2,Bob"), nil
}

func (p *CSVToJSONProcessor) ProcessData(data []byte) ([]byte, error) {
	// Simulate CSV → JSON conversion
	return []byte(`[{"id":"1","name":"Alice"},{"id":"2","name":"Bob"}]`), nil
}

func (p *CSVToJSONProcessor) WriteData(data []byte) error {
	fmt.Printf("WRITE to %s: %s\n", p.outputFile, data)
	return nil
}

// Concrete processor: Encrypt data
type EncryptProcessor struct {
	BaseProcessor
	key string
}

func (p *EncryptProcessor) ReadData() ([]byte, error) {
	return []byte("sensitive data"), nil
}

func (p *EncryptProcessor) ProcessData(data []byte) ([]byte, error) {
	// Simulate encryption (XOR with key[0] for demo)
	result := make([]byte, len(data))
	for i, b := range data {
		result[i] = b ^ p.key[0]
	}
	return result, nil
}

func (p *EncryptProcessor) WriteData(data []byte) error {
	fmt.Printf("ENCRYPTED: %x\n", data)
	return nil
}

// ─────────────────────────────────────────────────────────────────────────────
// Approach B: Functional hooks (more flexible, Go-idiomatic)
// ─────────────────────────────────────────────────────────────────────────────

type Pipeline struct {
	Read    func() ([]byte, error)
	Process func([]byte) ([]byte, error)
	Write   func([]byte) error
	OnDone  func(n int) // optional hook
}

func (p Pipeline) Run() error {
	data, err := p.Read()
	if err != nil {
		return fmt.Errorf("read: %w", err)
	}
	out, err := p.Process(data)
	if err != nil {
		return fmt.Errorf("process: %w", err)
	}
	if err := p.Write(out); err != nil {
		return fmt.Errorf("write: %w", err)
	}
	if p.OnDone != nil {
		p.OnDone(len(out))
	}
	return nil
}

func TemplateDemos() {
	// Interface-based
	csv := &CSVToJSONProcessor{inputFile: "data.csv", outputFile: "data.json"}
	_ = RunPipeline(csv)

	enc := &EncryptProcessor{key: "secret"}
	_ = RunPipeline(enc)

	// Functional hooks — compose inline, no new types needed
	pipe := Pipeline{
		Read:    func() ([]byte, error) { return []byte("hello"), nil },
		Process: func(b []byte) ([]byte, error) { return append(b, '!'), nil },
		Write:   func(b []byte) error { fmt.Printf("output: %s\n", b); return nil },
		OnDone:  func(n int) { fmt.Printf("done: %d bytes\n", n) },
	}
	_ = pipe.Run()
}

// =============================================================================
// STATE PATTERN
// =============================================================================

// ─────────────────────────────────────────────────────────────────────────────
// Example: Traffic Light
// ─────────────────────────────────────────────────────────────────────────────

// State interface — every state implements these
type TrafficLightState interface {
	Next(ctx *TrafficLight) // transition to next state
	Color() string
	CanGo() bool
}

// Context — holds the current state
type TrafficLight struct {
	state TrafficLightState
}

func NewTrafficLight() *TrafficLight {
	return &TrafficLight{state: &RedState{}}
}

func (t *TrafficLight) SetState(s TrafficLightState) { t.state = s }
func (t *TrafficLight) Next()                        { t.state.Next(t) }
func (t *TrafficLight) Color() string                { return t.state.Color() }
func (t *TrafficLight) CanGo() bool                  { return t.state.CanGo() }

// Concrete States
type RedState struct{}

func (s *RedState) Color() string        { return "RED" }
func (s *RedState) CanGo() bool          { return false }
func (s *RedState) Next(t *TrafficLight) { t.SetState(&GreenState{}) }

type GreenState struct{}

func (s *GreenState) Color() string        { return "GREEN" }
func (s *GreenState) CanGo() bool          { return true }
func (s *GreenState) Next(t *TrafficLight) { t.SetState(&YellowState{}) }

type YellowState struct{}

func (s *YellowState) Color() string        { return "YELLOW" }
func (s *YellowState) CanGo() bool          { return false }
func (s *YellowState) Next(t *TrafficLight) { t.SetState(&RedState{}) }

// ─────────────────────────────────────────────────────────────────────────────
// Example 2: Order state machine (more realistic)
// ─────────────────────────────────────────────────────────────────────────────

type OrderState interface {
	Ship(o *Order) error
	Cancel(o *Order) error
	Deliver(o *Order) error
	Name() string
}

type Order struct {
	ID    string
	state OrderState
}

func NewOrder(id string) *Order { return &Order{ID: id, state: &PendingState{}} }
func (o *Order) State() string  { return o.state.Name() }
func (o *Order) Ship() error    { return o.state.Ship(o) }
func (o *Order) Cancel() error  { return o.state.Cancel(o) }
func (o *Order) Deliver() error { return o.state.Deliver(o) }

type PendingState struct{}

func (s *PendingState) Name() string { return "Pending" }
func (s *PendingState) Ship(o *Order) error {
	fmt.Printf("Order %s: Pending → Shipped\n", o.ID)
	o.state = &ShippedState{}
	return nil
}
func (s *PendingState) Cancel(o *Order) error {
	fmt.Printf("Order %s: Pending → Cancelled\n", o.ID)
	o.state = &CancelledState{}
	return nil
}
func (s *PendingState) Deliver(o *Order) error {
	return fmt.Errorf("order %s: cannot deliver from Pending", o.ID)
}

type ShippedState struct{}

func (s *ShippedState) Name() string { return "Shipped" }
func (s *ShippedState) Ship(o *Order) error {
	return fmt.Errorf("order %s: already shipped", o.ID)
}
func (s *ShippedState) Cancel(o *Order) error {
	return fmt.Errorf("order %s: cannot cancel after shipping", o.ID)
}
func (s *ShippedState) Deliver(o *Order) error {
	fmt.Printf("Order %s: Shipped → Delivered\n", o.ID)
	o.state = &DeliveredState{}
	return nil
}

type DeliveredState struct{}

func (s *DeliveredState) Name() string           { return "Delivered" }
func (s *DeliveredState) Ship(o *Order) error    { return fmt.Errorf("already delivered") }
func (s *DeliveredState) Cancel(o *Order) error  { return fmt.Errorf("already delivered") }
func (s *DeliveredState) Deliver(o *Order) error { return fmt.Errorf("already delivered") }

type CancelledState struct{}

func (s *CancelledState) Name() string           { return "Cancelled" }
func (s *CancelledState) Ship(o *Order) error    { return fmt.Errorf("order cancelled") }
func (s *CancelledState) Cancel(o *Order) error  { return fmt.Errorf("already cancelled") }
func (s *CancelledState) Deliver(o *Order) error { return fmt.Errorf("order cancelled") }

func StateDemo() {
	// Traffic light
	light := NewTrafficLight()
	for i := 0; i < 6; i++ {
		fmt.Printf("Light: %s (canGo: %v)\n", light.Color(), light.CanGo())
		light.Next()
	}

	// Order state machine
	fmt.Println()
	order := NewOrder("ORD-001")
	fmt.Println("State:", order.State())

	if err := order.Deliver(); err != nil {
		fmt.Println("Error:", err)
	}
	_ = order.Ship()
	fmt.Println("State:", order.State())
	_ = order.Deliver()
	fmt.Println("State:", order.State())
	if err := order.Cancel(); err != nil {
		fmt.Println("Error:", err)
	}
}

// =============================================================================
// TRADEOFFS
// =============================================================================
//
// TEMPLATE METHOD:
//   ✅ Eliminates code duplication — the algorithm skeleton is written once.
//   ✅ Easy to extend — add a new variant by embedding BaseProcessor.
//   ❌ Go's lack of inheritance means the "template" must be a free function
//      (RunPipeline), not a method — less intuitive for those expecting OOP.
//   ❌ Interface approach forces implementing ALL methods, even irrelevant ones.
//      (Mitigate: embed BaseProcessor for default no-ops.)
//   ❌ Functional hooks are simpler but lose the ability to carry state naturally.
//
//   USE WHEN:
//   - You have a fixed algorithm with varying steps (data processing pipelines,
//     test setup/teardown, HTTP request handling, report generation).
//   - testing.T's TestMain — setup/teardown structure is Template Method.
//
// STATE:
//   ✅ Eliminates large switch(state) blocks — each state handles its own logic.
//   ✅ Adding a new state = adding a new struct — no existing code changes.
//   ✅ State transitions are explicit and auditable.
//   ❌ Many small state structs — can feel like overkill for 2-3 states.
//   ❌ State must hold a reference back to context (or context passes itself in)
//      — creates coupling.
//
//   USE WHEN:
//   - Object behavior changes significantly based on state.
//   - State transitions have business rules (can't ship a cancelled order).
//   - States > 3 and transitions > 5.
//
//   AVOID STATE when a simple enum + switch suffices (< 3 states, simple logic).
//
// REAL-WORLD GO:
//   TEMPLATE METHOD:
//   - testing.T — Test / TestMain / Cleanup = template method lifecycle
//   - http.Handler — ServeHTTP is a template; middleware fills in the steps
//   - database/sql.Tx — Begin/Exec*/Commit/Rollback = skeleton
//   STATE:
//   - net.Conn — states: connected, closed, half-closed
//   - sync.Mutex — states: unlocked, locked (internally)
//   - context — states: active, cancelled, deadline exceeded
//   - TCP connection in net package — internal state machine
// =============================================================================
