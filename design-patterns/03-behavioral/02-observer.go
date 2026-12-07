// =============================================================================
// BEHAVIORAL PATTERN 2: OBSERVER
// =============================================================================
//
// CLASSIC DEFINITION (GoF):
//   Define a one-to-many dependency between objects so that when one object
//   changes state, all its dependents are notified and updated automatically.
//
// GO ADAPTATION:
//   Three idiomatic Go approaches:
//   A) Callback slice — simplest, synchronous
//   B) Channel fan-out — concurrent, decoupled (Go-specific)
//   C) Interface-based — closest to classic GoF
//
//   Go channels make the async variant MUCH cleaner than in Java/C++ because
//   you don't need thread-safety plumbing — channels ARE the thread-safety.
//
// IS IT DIFFERENT FROM CLASSIC?
//   The channel-based version is uniquely Go. The others are same concept,
//   simpler implementation (no abstract Subject/Observer classes).
//
// =============================================================================

package behavioral

import (
	"fmt"
	"sync"
)

// =============================================================================
// APPROACH A: CALLBACK-BASED OBSERVER (simplest — synchronous)
// =============================================================================

type EventType string

const (
	EventUserCreated EventType = "user.created"
	EventUserDeleted EventType = "user.deleted"
	EventOrderPlaced EventType = "order.placed"
)

type Event struct {
	Type    EventType
	Payload map[string]string
}

// Observer is just a function — no interface needed for single-method observation.
type EventHandler func(e Event)

type EventBus struct {
	mu       sync.RWMutex
	handlers map[EventType][]EventHandler
}

func NewEventBus() *EventBus {
	return &EventBus{handlers: make(map[EventType][]EventHandler)}
}

// Subscribe registers a handler for an event type. Returns an unsubscribe func.
func (b *EventBus) Subscribe(t EventType, h EventHandler) func() {
	b.mu.Lock()
	b.handlers[t] = append(b.handlers[t], h)
	b.mu.Unlock()

	// Returning an unsubscribe function is idiomatic Go — no need for a token type.
	// Limitation: this implementation doesn't actually remove — see interface version below.
	return func() {
		b.mu.Lock()
		defer b.mu.Unlock()
		handlers := b.handlers[t]
		// find and remove — O(n) but fine for small subscriber lists
		for i, existing := range handlers {
			// Can't compare funcs directly — this is a limitation of the callback approach.
			// Solution: wrap in a struct with an ID (see interface version).
			_ = existing
			_ = i
		}
		// NOTE: can't remove by func value — this is the callback approach's weakness.
		// For proper unsubscribe, use the interface approach below.
	}
}

// Publish notifies all subscribers synchronously.
func (b *EventBus) Publish(e Event) {
	b.mu.RLock()
	handlers := make([]EventHandler, len(b.handlers[e.Type]))
	copy(handlers, b.handlers[e.Type]) // copy so we don't hold lock during call
	b.mu.RUnlock()

	for _, h := range handlers {
		h(e) // called without lock — handlers can re-subscribe
	}
}

// =============================================================================
// APPROACH B: INTERFACE-BASED OBSERVER (GoF-style, with proper unsubscribe)
// =============================================================================

// Observer interface — implement this to receive events
type Observer interface {
	OnEvent(e Event)
}

// Subject interface — the thing being observed
type Subject interface {
	Subscribe(o Observer) int // returns subscription ID
	Unsubscribe(id int)
	Notify(e Event)
}

type ConcreteSubject struct {
	mu     sync.RWMutex
	subs   map[int]Observer
	nextID int
}

func NewConcreteSubject() *ConcreteSubject {
	return &ConcreteSubject{subs: make(map[int]Observer)}
}

func (s *ConcreteSubject) Subscribe(o Observer) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.nextID++
	s.subs[s.nextID] = o
	return s.nextID
}

func (s *ConcreteSubject) Unsubscribe(id int) {
	s.mu.Lock()
	delete(s.subs, id)
	s.mu.Unlock()
}

func (s *ConcreteSubject) Notify(e Event) {
	s.mu.RLock()
	observers := make([]Observer, 0, len(s.subs))
	for _, o := range s.subs {
		observers = append(observers, o)
	}
	s.mu.RUnlock()

	for _, o := range observers {
		o.OnEvent(e) // without lock
	}
}

// Concrete observers
type EmailNotificationObserver struct{ email string }

func (o *EmailNotificationObserver) OnEvent(e Event) {
	fmt.Printf("EMAIL to %s: event=%s payload=%v\n", o.email, e.Type, e.Payload)
}

type AuditLogObserver struct{ logFile string }

func (o *AuditLogObserver) OnEvent(e Event) {
	fmt.Printf("AUDIT LOG (%s): event=%s payload=%v\n", o.logFile, e.Type, e.Payload)
}

type MetricsObserver struct {
	mu     sync.Mutex
	counts map[EventType]int
}

func NewMetricsObserver() *MetricsObserver {
	return &MetricsObserver{counts: make(map[EventType]int)}
}

func (o *MetricsObserver) OnEvent(e Event) {
	o.mu.Lock()
	o.counts[e.Type]++
	o.mu.Unlock()
}

func (o *MetricsObserver) Report() {
	o.mu.Lock()
	defer o.mu.Unlock()
	for k, v := range o.counts {
		fmt.Printf("METRIC: %s → %d events\n", k, v)
	}
}

// =============================================================================
// APPROACH C: CHANNEL-BASED OBSERVER (async, Go-specific)
// =============================================================================
// Each subscriber gets a buffered channel. Publisher sends to channels.
// Subscriber reads from its channel in its own goroutine.
// No direct coupling between publisher and subscriber logic.

type ChannelBus struct {
	mu   sync.RWMutex
	subs map[EventType][]chan Event
}

func NewChannelBus() *ChannelBus {
	return &ChannelBus{subs: make(map[EventType][]chan Event)}
}

// Subscribe returns a channel the caller reads from.
// The caller is responsible for draining/closing behavior.
func (b *ChannelBus) Subscribe(t EventType, bufSize int) <-chan Event {
	ch := make(chan Event, bufSize)
	b.mu.Lock()
	b.subs[t] = append(b.subs[t], ch)
	b.mu.Unlock()
	return ch
}

// Publish sends to all subscriber channels. Non-blocking — drops if buffer full.
func (b *ChannelBus) Publish(e Event) {
	b.mu.RLock()
	subs := make([]chan Event, len(b.subs[e.Type]))
	copy(subs, b.subs[e.Type])
	b.mu.RUnlock()

	for _, ch := range subs {
		select {
		case ch <- e:
		default:
			fmt.Printf("WARN: subscriber channel full, dropping event %s\n", e.Type)
		}
	}
}

// Close shuts down all subscriber channels.
func (b *ChannelBus) Close() {
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, channels := range b.subs {
		for _, ch := range channels {
			close(ch)
		}
	}
	b.subs = make(map[EventType][]chan Event)
}

// =============================================================================
// DEMO
// =============================================================================

func ObserverDemo() {
	fmt.Println("=== Interface Observer ===")
	subject := NewConcreteSubject()

	email := &EmailNotificationObserver{email: "admin@example.com"}
	audit := &AuditLogObserver{logFile: "/var/log/audit.log"}
	metrics := NewMetricsObserver()

	id1 := subject.Subscribe(email)
	id2 := subject.Subscribe(audit)
	_ = subject.Subscribe(metrics)

	subject.Notify(Event{Type: EventUserCreated, Payload: map[string]string{"id": "u1"}})
	subject.Notify(Event{Type: EventOrderPlaced, Payload: map[string]string{"order": "o1"}})

	subject.Unsubscribe(id1) // email no longer notified
	subject.Notify(Event{Type: EventUserDeleted, Payload: map[string]string{"id": "u1"}})

	metrics.Report()
	_ = id2

	fmt.Println("\n=== Channel Observer (async) ===")
	bus := NewChannelBus()
	userCh := bus.Subscribe(EventUserCreated, 10)
	orderCh := bus.Subscribe(EventOrderPlaced, 10)

	var wg sync.WaitGroup

	wg.Add(1)
	go func() {
		defer wg.Done()
		for e := range userCh {
			fmt.Printf("User subscriber received: %v\n", e.Payload)
		}
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		for e := range orderCh {
			fmt.Printf("Order subscriber received: %v\n", e.Payload)
		}
	}()

	bus.Publish(Event{Type: EventUserCreated, Payload: map[string]string{"id": "u2"}})
	bus.Publish(Event{Type: EventOrderPlaced, Payload: map[string]string{"order": "o2"}})
	bus.Publish(Event{Type: EventUserCreated, Payload: map[string]string{"id": "u3"}})

	bus.Close() // closes all channels → goroutines exit their range loops
	wg.Wait()
}

// =============================================================================
// TRADEOFFS
// =============================================================================
//
// CALLBACK-BASED:
//   ✅ Simple to implement
//   ✅ Low overhead
//   ❌ Can't unsubscribe by function value (func comparison not allowed in Go)
//   ❌ Synchronous — slow observers block the publisher
//   USE WHEN: few subscribers, no unsubscribe needed, single-threaded
//
// INTERFACE-BASED:
//   ✅ Proper unsubscribe by subscription ID
//   ✅ Observers can be tested in isolation
//   ✅ Matches GoF pattern most closely
//   ❌ Still synchronous unless you add goroutines inside Notify
//   ❌ Slow observer blocks Notify loop
//   USE WHEN: need unsubscribe, want testable observers
//
// CHANNEL-BASED:
//   ✅ Async — publisher never blocks on subscriber processing
//   ✅ Natural Go idiom
//   ✅ Subscriber goroutine decoupled from publisher goroutine
//   ❌ Buffered channels → drops when full (must handle this)
//   ❌ More goroutines → more memory
//   ❌ Unsubscribe is complex — must also drain/close the channel
//   USE WHEN: async delivery needed, high-throughput, microservice-like within process
//
// PITFALLS (all versions):
//   - Notify while holding a lock → deadlock if observer calls back into the subject.
//     ALWAYS copy the subscriber list, release lock, then notify.
//   - Observer panics → crashes the publisher's goroutine.
//     Wrap in recover in Notify if observers are untrusted.
//   - Memory leak: subscribers registered but never unregistered.
//     Use weak references or ensure Close/Unsubscribe is called.
//
// REAL-WORLD GO:
//   - database/sql: ConnectListener (driver-level)
//   - fsnotify library: channel-based file system events
//   - Kubernetes controller-runtime: informer/handler pattern = Observer
//   - React-query / SWR (frontend) — same pattern in JS
//   - Every event-driven framework is Observer at its core
// =============================================================================
