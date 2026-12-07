// Topic 13: LLD Patterns — idiomatic Go patterns for design interviews
//
// KEY CONCEPTS:
//   - Functional Options: flexible, readable constructors
//   - Constructor pattern: NewXxx() *Xxx
//   - Interface-based Dependency Injection: testable by design
//   - Strategy pattern: swappable interface field
//   - Observer/Event Bus: channels as event buses
//   - Builder-ish pattern: method chaining
//
// WHY THESE MATTER FOR LLD INTERVIEWS:
//   LLD questions (design a Parking Lot, Library System, etc.) require you to
//   structure code properly. In Go, interviewers expect:
//   1. Interfaces for abstractions (not concrete types in function signatures)
//   2. Constructor functions (NewXxx) not naked struct literals
//   3. Dependency injection (pass dependencies, don't create them inside)
//   4. Clean error handling at every level
//   These patterns are the vocabulary of idiomatic Go LLD.
//
// HOW TO RUN:
//   cd go-fundamentals && go run ./13-patterns/
package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	// --- Section: Functional Options Pattern ---
	fmt.Println("=== Functional Options Pattern ===")

	// Problem: HTTPClient has many optional config fields.
	// Bad approach: constructor with 10 parameters (confusing, hard to read)
	// Bad approach: separate config struct that's always partially filled
	// Good approach: functional options

	// Default client
	client1 := NewHTTPClient()
	fmt.Println("default client:", client1)

	// Custom client — only specify what you want to change
	client2 := NewHTTPClient(
		WithTimeout(30*time.Second),
		WithMaxRetries(5),
		WithBaseURL("https://api.example.com"),
		WithHeader("Authorization", "Bearer token123"),
	)
	fmt.Println("custom client:", client2)

	// WHY functional options:
	// - Self-documenting: WithTimeout(30s) is clear
	// - Optional: omit anything you don't need
	// - Extendable: add new options without breaking existing callers
	// - Default-safe: unspecified options get sensible defaults

	// --- Section: Constructor Pattern ---
	fmt.Println("\n=== Constructor Pattern ===")

	// NewXxx returns *Xxx — encapsulates initialization logic.
	// This is Go's answer to constructors in OOP.
	store := NewUserStore()
	store.Add(User{ID: 1, Name: "Alice", Email: "alice@example.com"})
	store.Add(User{ID: 2, Name: "Bob", Email: "bob@example.com"})

	u, err := store.Get(1)
	if err != nil {
		fmt.Println("error:", err)
	} else {
		fmt.Println("found user:", u)
	}

	// --- Section: Interface-based Dependency Injection ---
	fmt.Println("\n=== Interface-based Dependency Injection ===")

	// NotificationService depends on a Notifier interface, not a concrete type.
	// WHY: In tests, you swap with MockNotifier. In production, use RealNotifier.

	realNotifier := &ConsoleNotifier{}
	svc := NewNotificationService(realNotifier)
	svc.NotifyUser(1, "Your order has shipped!")
	svc.NotifyUser(2, "Payment received")

	// Swap dependency for testing
	mockNotifier := &MockNotifier{}
	testSvc := NewNotificationService(mockNotifier)
	testSvc.NotifyUser(99, "test message")
	fmt.Println("mock received:", mockNotifier.Received())

	// --- Section: Strategy Pattern ---
	fmt.Println("\n=== Strategy Pattern ===")

	// Strategy: the algorithm is an interface field — swappable at runtime.
	// Used for: sorting algorithms, pricing strategies, auth methods, etc.

	sorter := &DataSorter{strategy: &AscendingSort{}}
	data := []int{5, 2, 8, 1, 9, 3}
	sorted := sorter.Sort(data)
	fmt.Println("ascending sort:", sorted)

	sorter.SetStrategy(&DescendingSort{})
	sorted2 := sorter.Sort(data)
	fmt.Println("descending sort:", sorted2)

	// --- Section: Event Bus ---
	fmt.Println("\n=== Event Bus (Observer Pattern) ===")

	bus := NewEventBus()

	// Subscribe to events
	orderCh := bus.Subscribe("order.placed")
	emailCh := bus.Subscribe("order.placed")

	// Publish an event
	bus.Publish("order.placed", "order-123")
	bus.Publish("order.placed", "order-456")

	// Give goroutines time to receive
	time.Sleep(20 * time.Millisecond)

	// Drain channels
	fmt.Println("order handler received:", drain(orderCh))
	fmt.Println("email handler received:", drain(emailCh))

	// --- Section: Builder-ish pattern with method chaining ---
	fmt.Println("\n=== Query Builder (method chaining) ===")

	query := NewQuery("users").
		Where("age > 18").
		Where("active = true").
		OrderBy("name").
		Limit(10)

	fmt.Println("built query:", query.Build())
}

// ============================================================
// Functional Options Pattern
// ============================================================

// HTTPClient is configured via functional options.
type HTTPClient struct {
	baseURL    string
	timeout    time.Duration
	maxRetries int
	headers    map[string]string
}

func (c *HTTPClient) String() string {
	return fmt.Sprintf("HTTPClient{baseURL:%q timeout:%v retries:%d headers:%v}",
		c.baseURL, c.timeout, c.maxRetries, c.headers)
}

// ClientOption is the functional option type.
// Each option is a function that modifies an HTTPClient.
type ClientOption func(*HTTPClient)

// WithTimeout sets the request timeout.
func WithTimeout(d time.Duration) ClientOption {
	return func(c *HTTPClient) {
		c.timeout = d
	}
}

// WithMaxRetries sets the retry count.
func WithMaxRetries(n int) ClientOption {
	return func(c *HTTPClient) {
		c.maxRetries = n
	}
}

// WithBaseURL sets the base URL.
func WithBaseURL(url string) ClientOption {
	return func(c *HTTPClient) {
		c.baseURL = url
	}
}

// WithHeader adds a default header.
func WithHeader(key, value string) ClientOption {
	return func(c *HTTPClient) {
		c.headers[key] = value
	}
}

// NewHTTPClient creates a client with defaults, then applies options.
// This is the core of the functional options pattern.
func NewHTTPClient(opts ...ClientOption) *HTTPClient {
	c := &HTTPClient{
		baseURL:    "http://localhost",
		timeout:    5 * time.Second,
		maxRetries: 3,
		headers:    make(map[string]string),
	}
	for _, opt := range opts {
		opt(c) // apply each option to the client
	}
	return c
}

// ============================================================
// Constructor Pattern + DI
// ============================================================

type User struct {
	ID    int
	Name  string
	Email string
}

func (u User) String() string {
	return fmt.Sprintf("User{%d %s %s}", u.ID, u.Name, u.Email)
}

// UserStore manages users — uses a constructor for initialization.
type UserStore struct {
	mu    sync.RWMutex
	users map[int]User
}

// NewUserStore is the constructor — encapsulates initialization.
// Callers never write &UserStore{} directly.
func NewUserStore() *UserStore {
	return &UserStore{users: make(map[int]User)}
}

func (s *UserStore) Add(u User) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.users[u.ID] = u
}

func (s *UserStore) Get(id int) (User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	u, ok := s.users[id]
	if !ok {
		return User{}, fmt.Errorf("user %d not found", id)
	}
	return u, nil
}

// ============================================================
// Interface-based Dependency Injection
// ============================================================

// Notifier is the interface — the service depends on this, not a concrete type.
type Notifier interface {
	Send(userID int, message string) error
}

// NotificationService depends on Notifier — testable, swappable.
type NotificationService struct {
	notifier Notifier
}

// NewNotificationService injects the dependency — don't create notifier inside.
func NewNotificationService(n Notifier) *NotificationService {
	return &NotificationService{notifier: n}
}

func (s *NotificationService) NotifyUser(userID int, msg string) {
	if err := s.notifier.Send(userID, msg); err != nil {
		fmt.Println("notification failed:", err)
	}
}

// ConsoleNotifier is the production implementation.
type ConsoleNotifier struct{}

func (n *ConsoleNotifier) Send(userID int, msg string) error {
	fmt.Printf("  [NOTIFY] user=%d: %s\n", userID, msg)
	return nil
}

// MockNotifier is the test implementation — records what it received.
type MockNotifier struct {
	mu       sync.Mutex
	received []string
}

func (m *MockNotifier) Send(userID int, msg string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.received = append(m.received, fmt.Sprintf("user=%d: %s", userID, msg))
	return nil
}

func (m *MockNotifier) Received() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.received
}

// ============================================================
// Strategy Pattern
// ============================================================

// SortStrategy is the strategy interface.
type SortStrategy interface {
	Sort(data []int) []int
}

// DataSorter holds a swappable strategy.
type DataSorter struct {
	strategy SortStrategy
}

func (d *DataSorter) Sort(data []int) []int {
	return d.strategy.Sort(data)
}

func (d *DataSorter) SetStrategy(s SortStrategy) {
	d.strategy = s
}

type AscendingSort struct{}

func (a *AscendingSort) Sort(data []int) []int {
	result := make([]int, len(data))
	copy(result, data)
	// simple bubble sort for illustration
	for i := range result {
		for j := i + 1; j < len(result); j++ {
			if result[j] < result[i] {
				result[i], result[j] = result[j], result[i]
			}
		}
	}
	return result
}

type DescendingSort struct{}

func (d *DescendingSort) Sort(data []int) []int {
	result := make([]int, len(data))
	copy(result, data)
	for i := range result {
		for j := i + 1; j < len(result); j++ {
			if result[j] > result[i] {
				result[i], result[j] = result[j], result[i]
			}
		}
	}
	return result
}

// ============================================================
// Event Bus (Observer Pattern)
// ============================================================

// EventBus routes published events to all subscribers of a topic.
type EventBus struct {
	mu          sync.RWMutex
	subscribers map[string][]chan string
}

func NewEventBus() *EventBus {
	return &EventBus{subscribers: make(map[string][]chan string)}
}

// Subscribe returns a channel that receives events for the given topic.
func (b *EventBus) Subscribe(topic string) <-chan string {
	b.mu.Lock()
	defer b.mu.Unlock()
	ch := make(chan string, 10) // buffered so Publish doesn't block
	b.subscribers[topic] = append(b.subscribers[topic], ch)
	return ch
}

// Publish sends the event to all subscribers of the topic.
func (b *EventBus) Publish(topic, event string) {
	b.mu.RLock()
	defer b.mu.RUnlock()
	for _, ch := range b.subscribers[topic] {
		ch <- event // non-blocking because buffered
	}
}

func drain(ch <-chan string) []string {
	var result []string
	for {
		select {
		case v := <-ch:
			result = append(result, v)
		default:
			return result
		}
	}
}

// ============================================================
// Query Builder (method chaining)
// ============================================================

// Query is built incrementally using method chaining.
type Query struct {
	table      string
	conditions []string
	orderField string
	limitVal   int
}

func NewQuery(table string) *Query {
	return &Query{table: table}
}

// Where adds a condition — returns *Query for chaining.
func (q *Query) Where(condition string) *Query {
	q.conditions = append(q.conditions, condition)
	return q // return self for chaining
}

// OrderBy sets the order field.
func (q *Query) OrderBy(field string) *Query {
	q.orderField = field
	return q
}

// Limit sets the result limit.
func (q *Query) Limit(n int) *Query {
	q.limitVal = n
	return q
}

// Build produces the final query string.
func (q *Query) Build() string {
	sql := fmt.Sprintf("SELECT * FROM %s", q.table)
	if len(q.conditions) > 0 {
		sql += " WHERE "
		for i, c := range q.conditions {
			if i > 0 {
				sql += " AND "
			}
			sql += c
		}
	}
	if q.orderField != "" {
		sql += fmt.Sprintf(" ORDER BY %s", q.orderField)
	}
	if q.limitVal > 0 {
		sql += fmt.Sprintf(" LIMIT %d", q.limitVal)
	}
	return sql
}
