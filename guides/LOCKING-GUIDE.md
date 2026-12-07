# Locking Guide for LLD in Go

## The Non-Negotiable Rule

**Every struct that owns a `map` must have a `sync.Mutex` or `sync.RWMutex`.**

Go maps are not safe for concurrent access. A concurrent read+write without a mutex
causes a runtime panic — not a data race, an outright crash. This is not optional.

```go
// ALWAYS do this
type SubscriberManager struct {
    subscribers map[string]*Subscriber
    mu          sync.RWMutex   // mandatory
}
```

---

## The Nested Locking Problem

In LLD you almost always have:

```
CoordinatorSystem
    └── ManagerA  (has its own mutex for its map)
    └── ManagerB  (has its own mutex for its map)
```

If the coordinator also has a mutex AND calls managers that acquire their own mutexes,
you get nested locking:

```
coordinator.mu.Lock()
    └── managerA.mu.Lock()   ← nested
    └── managerB.mu.Lock()   ← nested
```

This is not inherently broken — as long as the lock ORDER is always the same
(coordinator → managerA → managerB, never inverted), there is no deadlock.
But it IS redundant: the coordinator lock already serialises all calls, making
the manager locks meaningless since no two goroutines can reach the manager
at the same time anyway.

---

## The Three Patterns (Pick One)

### Pattern 1: Manager locks only — no coordinator lock (recommended)

Each manager protects itself. The coordinator has no lock of its own.

```go
type PubSubSystemImpl struct {
    topicManager      *TopicManager       // has its own mu
    subscriberManager *SubscriberManager  // has its own mu
    publisherManager  *PublisherManager   // has its own mu
    // NO mu here
}

func (p *PubSubSystemImpl) AddSubscriber(name string) error {
    // subscriberManager.CreateSubscriber acquires sm.mu internally
    return p.subscriberManager.CreateSubscriber(name)
}
```

**Pros:** Managers operate concurrently. AddSubscriber and AddTopic can run in parallel.

**Cons:** Operations that span two managers are not atomic. Between looking up a
subscriber and adding them to a topic, another goroutine could delete that subscriber.
In most LLD problems, this is acceptable because destructive operations are rare
or don't exist.

**Use when:** Operations mostly touch one manager per call. Most LLD problems.

---

### Pattern 2: Coordinator lock only — managers are lock-free

The coordinator owns the single system-wide lock. Managers have no locks.
Manager methods are pure logic — they read/write their maps without any locking,
trusting the caller to hold the coordinator lock.

```go
type PubSubSystemImpl struct {
    topicManager      *TopicManager       // NO mu
    subscriberManager *SubscriberManager  // NO mu
    mu                sync.RWMutex        // single lock for everything
}

func (p *PubSubSystemImpl) Subscribe(subName, topicName string) error {
    p.mu.Lock()
    defer p.mu.Unlock()
    // both operations are atomic under p.mu
    sub, err := p.subscriberManager.getSubscriber(subName)  // no internal lock
    if err != nil { return err }
    return p.topicManager.addSubscriberToTopic(topicName, sub) // no internal lock
}
```

**Pros:** Cross-manager operations are atomic. Simple — one lock, no nesting.

**Cons:** Everything serialises. Only one operation at a time system-wide.
Managers cannot be used safely in isolation (no self-protection).

**Use when:** You need atomic cross-manager operations AND destructive operations
(Delete, Remove) on one manager can race with reads of the same entity in another
manager. If no such destructive operation exists in your system, Pattern 1 is
sufficient even when a single function calls two managers.

---

### Pattern 3: Both locks — strict ordering

Both coordinator and managers have locks. Safe only if acquisition order is
always the same: coordinator → managerA → managerB. Never acquire a lower-level
lock first and then a higher-level one.

```
SAFE:   coordinator.mu → topicManager.mu → (topic-level lock if any)
UNSAFE: topicManager.mu → coordinator.mu  ← deadlock if another goroutine
                                             does coordinator.mu → topicManager.mu
```

**Pros:** Fine-grained concurrency AND atomic cross-manager operations.

**Cons:** Complex. Easy to get the order wrong. The coordinator lock makes manager
locks redundant anyway (since coordinator serialises all calls). Hard to justify
in an interview.

**Use when:** Almost never in LLD. Only in production systems where you need
both per-manager parallelism AND cross-manager atomicity with documented lock ordering.

---

## Decision Table

| Situation | Pattern |
|---|---|
| Operations touch one manager per call | Pattern 1 (manager locks only) |
| Operations span two managers, but no destructive ops on the entity | Pattern 1 — gap between calls is safe, coordinator lock not needed |
| Operations span two managers AND Delete/Remove on the same entity exists | Pattern 2 (coordinator lock only, lock-free managers) |
| Both required AND throughput critical | Pattern 3 (strict ordering — rare) |
| LLD interview, default choice | Pattern 1 or 2, state your choice explicitly |

---

## Read vs Write Locks

Use `sync.RWMutex` (not `sync.Mutex`) whenever a struct has frequent reads and
infrequent writes. Multiple goroutines can hold `RLock` simultaneously — only
`Lock` (write) is exclusive.

```go
// Read-only method → RLock
func (sm *SubscriberManager) GetSubscriber(name string) (*Subscriber, error) {
    sm.mu.RLock()
    defer sm.mu.RUnlock()
    ...
}

// Mutating method → Lock
func (sm *SubscriberManager) CreateSubscriber(name string) error {
    sm.mu.Lock()
    defer sm.mu.Unlock()
    ...
}
```

Rule of thumb: if the only operation is a map lookup → `RLock`. If anything
in the method writes to the map → `Lock`.

---

## The `defer mu.Unlock()` Rule

Always use `defer` for unlock. Never unlock manually unless you need to release
the lock BEFORE the function returns (e.g. to avoid holding a lock during I/O
or a long computation).

```go
// GOOD — defer guarantees unlock even on early return or panic
func (tm *TopicManager) Publish(...) error {
    tm.mu.Lock()
    // ... copy subscriber snapshot
    tm.mu.Unlock()   // manual — intentional: release before wg.Wait()

    wg.Wait()        // don't hold the lock while workers deliver messages
    return nil
}

// BAD — holding the lock during a long operation blocks all readers/writers
func (p *PubSubSystem) Publish(...) error {
    p.mu.Lock()
    defer p.mu.Unlock()
    return p.topicManager.Publish(...)  // Publish internally does wg.Wait() — p.mu held the whole time
}
```

When you need to release early: take a snapshot under the lock, unlock,
then operate on the snapshot.

---

## Interview Answer

> "In Go, maps are not goroutine-safe so every manager that owns a map gets
> its own `sync.RWMutex` — reads use `RLock`, writes use `Lock`. I avoid
> a coordinator-level lock on top of that to prevent double serialisation.
> If I have an operation that must atomically span two managers, I either
> accept the non-atomicity (fine for this problem) or I move the lock up
> to the coordinator and make the managers lock-free. I never nest both."
