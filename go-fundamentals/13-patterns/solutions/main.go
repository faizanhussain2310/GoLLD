// Solutions: Topic 13 — LLD Patterns
// Run: cd go-fundamentals && go run ./13-patterns/solutions/
package main

import (
	"errors"
	"fmt"
	"sync"
	"time"
)

// ============================================================
// Solution 1: HTTPClient with functional options + validation
// ============================================================

type HTTPClient struct {
	baseURL       string
	timeout       time.Duration
	maxRetries    int
	headers       map[string]string
	rateLimitRPS  int
}

type Option func(*HTTPClient)

func WithTimeout(d time.Duration) Option {
	return func(c *HTTPClient) { c.timeout = d }
}

func WithMaxRetries(n int) Option {
	return func(c *HTTPClient) { c.maxRetries = n }
}

func WithHeaders(headers map[string]string) Option {
	return func(c *HTTPClient) {
		for k, v := range headers {
			c.headers[k] = v
		}
	}
}

func WithRateLimitRPS(rps int) Option {
	return func(c *HTTPClient) { c.rateLimitRPS = rps }
}

func NewHTTPClient(baseURL string, opts ...Option) (*HTTPClient, error) {
	if baseURL == "" {
		return nil, errors.New("baseURL is required")
	}
	c := &HTTPClient{
		baseURL:    baseURL,
		timeout:    10 * time.Second,
		maxRetries: 3,
		headers:    make(map[string]string),
	}
	for _, opt := range opts {
		opt(c)
	}
	return c, nil
}

func (c *HTTPClient) Do(method, path string) (string, error) {
	fmt.Printf("  %s %s%s (timeout=%v retries=%d)\n", method, c.baseURL, path, c.timeout, c.maxRetries)
	return fmt.Sprintf("mock response from %s%s", c.baseURL, path), nil
}

func solution1() {
	fmt.Println("=== Solution 1: HTTPClient with functional options ===")

	_, err := NewHTTPClient("")
	fmt.Println("  empty baseURL:", err)

	client, err := NewHTTPClient("https://api.example.com",
		WithTimeout(30*time.Second),
		WithMaxRetries(5),
		WithHeaders(map[string]string{"Authorization": "Bearer xyz"}),
		WithRateLimitRPS(100),
	)
	if err != nil {
		fmt.Println("  error:", err)
		return
	}

	resp, _ := client.Do("GET", "/users")
	fmt.Println(" ", resp)
}

// ============================================================
// Solution 2: NotificationService with MultiNotifier
// ============================================================

type Notifier interface {
	Send(to, subject, body string) error
}

type EmailNotifier struct{}

func (e *EmailNotifier) Send(to, subject, body string) error {
	fmt.Printf("  [EMAIL] to=%s subject=%s\n", to, subject)
	return nil
}

type SMSNotifier struct{}

func (s *SMSNotifier) Send(to, subject, body string) error {
	fmt.Printf("  [SMS] to=%s body=%s\n", to, body)
	return nil
}

type MockNotifier struct {
	mu       sync.Mutex
	messages []string
}

func (m *MockNotifier) Send(to, subject, body string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.messages = append(m.messages, fmt.Sprintf("to=%s subject=%s", to, subject))
	return nil
}

func (m *MockNotifier) SentMessages() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.messages
}

// MultiNotifier fans out to all wrapped notifiers.
type MultiNotifier struct {
	notifiers []Notifier
}

func NewMultiNotifier(notifiers ...Notifier) *MultiNotifier {
	return &MultiNotifier{notifiers: notifiers}
}

func (m *MultiNotifier) Send(to, subject, body string) error {
	for _, n := range m.notifiers {
		if err := n.Send(to, subject, body); err != nil {
			return err
		}
	}
	return nil
}

type NotificationService struct {
	notifier Notifier
}

func NewNotificationService(n Notifier) *NotificationService {
	return &NotificationService{notifier: n}
}

func (s *NotificationService) SendWelcome(email, phone string) {
	s.notifier.Send(email, "Welcome!", "Thanks for signing up")
	s.notifier.Send(phone, "Welcome!", "Thanks for signing up via SMS")
}

func (s *NotificationService) SendAlert(adminEmail, msg string) {
	s.notifier.Send(adminEmail, "ALERT", msg)
}

func solution2() {
	fmt.Println("\n=== Solution 2: NotificationService ===")

	multi := NewMultiNotifier(&EmailNotifier{}, &SMSNotifier{})
	svc := NewNotificationService(multi)
	svc.SendWelcome("alice@example.com", "+1234567890")

	mock := &MockNotifier{}
	testSvc := NewNotificationService(mock)
	testSvc.SendAlert("admin@example.com", "disk usage > 90%")
	fmt.Println("  mock recorded:", mock.SentMessages())
}

// ============================================================
// Solution 3: EventBus
// ============================================================

type Event struct {
	Topic string
	Data  interface{}
	Time  time.Time
}

type EventBus struct {
	mu          sync.RWMutex
	subscribers map[string][]chan Event
}

func NewEventBus() *EventBus {
	return &EventBus{subscribers: make(map[string][]chan Event)}
}

func (b *EventBus) Subscribe(topic string) <-chan Event {
	b.mu.Lock()
	defer b.mu.Unlock()
	ch := make(chan Event, 20)
	b.subscribers[topic] = append(b.subscribers[topic], ch)
	return ch
}

func (b *EventBus) Unsubscribe(topic string, sub <-chan Event) {
	b.mu.Lock()
	defer b.mu.Unlock()
	subs := b.subscribers[topic]
	for i, ch := range subs {
		if ch == sub {
			b.subscribers[topic] = append(subs[:i], subs[i+1:]...)
			close(ch) // close so range loops exit
			return
		}
	}
}

func (b *EventBus) Publish(topic string, data interface{}) {
	b.mu.RLock()
	defer b.mu.RUnlock()
	event := Event{Topic: topic, Data: data, Time: time.Now()}
	for _, ch := range b.subscribers[topic] {
		ch <- event
	}
}

func (b *EventBus) Close() {
	b.mu.Lock()
	defer b.mu.Unlock()
	for topic, subs := range b.subscribers {
		for _, ch := range subs {
			close(ch)
		}
		delete(b.subscribers, topic)
	}
}

func solution3() {
	fmt.Println("\n=== Solution 3: EventBus ===")

	bus := NewEventBus()

	handler1 := bus.Subscribe("user.created")
	handler2 := bus.Subscribe("user.created")
	orderHandler := bus.Subscribe("order.placed")

	bus.Publish("user.created", "user-alice")
	bus.Publish("user.created", "user-bob")
	bus.Publish("order.placed", "order-001")

	time.Sleep(10 * time.Millisecond)

	drain := func(ch <-chan Event, label string) {
		for {
			select {
			case e, ok := <-ch:
				if !ok {
					fmt.Printf("  %s: channel closed\n", label)
					return
				}
				fmt.Printf("  %s received: %v\n", label, e.Data)
			default:
				return
			}
		}
	}

	drain(handler1, "handler1")
	drain(handler2, "handler2")
	drain(orderHandler, "orderHandler")

	// Unsubscribe handler2 and publish again
	bus.Unsubscribe("user.created", handler2)
	bus.Publish("user.created", "user-charlie")
	time.Sleep(10 * time.Millisecond)
	drain(handler1, "handler1 after unsub")

	// Close bus
	bus.Close()
}

func main() {
	solution1()
	solution2()
	solution3()
}
