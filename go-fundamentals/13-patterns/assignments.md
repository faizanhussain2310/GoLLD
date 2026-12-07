# Assignments — Topic 13: LLD Patterns

These assignments are mini-LLD problems — exactly the kind of thing interviewers ask.

---

## Assignment 1: HTTPClient with Functional Options

**Spec:**
- Design an `HTTPClient` with these configurable options:
  - `BaseURL string` (required — pass as first arg, not as option)
  - `Timeout time.Duration` (default: 10s)
  - `MaxRetries int` (default: 3)
  - `Headers map[string]string` (default: empty)
  - `RateLimitRPS int` (requests per second, default: 0 = unlimited)
- Implement `NewHTTPClient(baseURL string, opts ...Option) *HTTPClient`
- Implement a `Do(method, path string) (string, error)` that just prints the request and returns a mock response
- Add validation in the constructor: return an error if baseURL is empty

Change signature to: `NewHTTPClient(baseURL string, opts ...Option) (*HTTPClient, error)`

**Skill practiced:** Functional options, constructor validation, option composition.

**Hint:** A good convention: options are named `With<Field>`. Each returns an `Option` (which is `func(*HTTPClient)`).

---

## Assignment 2: NotificationService with Multiple Notifiers

**Spec:**
- Define `Notifier` interface with `Send(to, subject, body string) error`
- Implement:
  - `EmailNotifier` — prints `"[EMAIL] to=<to> subject=<subject>"`
  - `SMSNotifier` — prints `"[SMS] to=<to> body=<body>"`
  - `MockNotifier` — records all calls, exposes `SentMessages() []string`
- Define `MultiNotifier` — wraps multiple Notifiers, fans out to all
- Define `NotificationService` with `NewNotificationService(n Notifier) *NotificationService`
  - Methods: `SendWelcome(userEmail, userPhone string)` and `SendAlert(adminEmail, msg string)`
- In main, use MultiNotifier to send to both email and SMS at once
- Then swap in MockNotifier and verify calls were recorded

**Skill practiced:** Interface-based DI, multiple implementations, composite/multi notifier pattern.

**Hint:** `MultiNotifier` holds `[]Notifier` and iterates them in `Send`.

---

## Assignment 3: In-memory EventBus

**Spec:**
- Implement `EventBus` with:
  - `Subscribe(topic string) <-chan Event`
  - `Unsubscribe(topic string, ch <-chan Event)`
  - `Publish(topic string, data interface{})`
  - `Close()` — closes all subscriber channels
- Define `Event` struct with `Topic string`, `Data interface{}`, `Timestamp time.Time`
- Make it thread-safe
- In main:
  - Subscribe two handlers to `"user.created"` and one to `"order.placed"`
  - Publish several events to both topics
  - Show that both handlers receive `"user.created"` events
  - Unsubscribe one handler and publish again — verify it no longer receives
  - Call `Close()` and verify all `range` loops on subscriber channels exit

**Skill practiced:** Observer pattern, channel lifecycle management, thread safety, clean shutdown.

**Hint:**
- `Subscribe` creates a buffered channel, stores it, returns receive-only view
- `Publish` sends to all subscribed channels for the topic (hold RLock)
- `Unsubscribe` removes the channel from the list (hold Lock), closes the channel
- `Close` closes all channels (so range loops exit)
- Be careful: close a channel only once
