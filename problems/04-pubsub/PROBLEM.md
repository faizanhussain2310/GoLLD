# Problem 4: In-Memory Pub/Sub System

**Difficulty:** ⭐⭐⭐⭐
**Estimated time:** 2–3 hours

---

## Context

You're building an in-process event bus. Producers publish events to named topics; subscribers receive events asynchronously. Think: decoupling services in a monolith, or a testing substitute for Kafka/NATS. It must handle many topics, many subscribers per topic, slow subscribers, and clean shutdown.

---

## Functional Requirements

1. **Core API:**
   ```go
   type Broker interface {
       Publish(ctx context.Context, topic string, msg Message) error
       Subscribe(topic string, opts ...SubOption) (Subscription, error)
       Close() error
   }

   type Subscription interface {
       Ch() <-chan Message   // subscriber reads from here
       Unsubscribe() error
       Topic() string
   }

   type Message struct {
       ID        string       // unique, UUID or monotonic counter
       Topic     string
       Payload   []byte       // or any
       Timestamp time.Time
       Metadata  map[string]string
   }
   ```
2. **Topics are dynamic.** Created on first publish/subscribe, no registration needed.
3. **Fan-out.** Each subscriber on a topic gets every message published to that topic.
4. **Wildcard topics (stretch):** `orders.*` matches `orders.created`, `orders.updated`.
5. **Slow subscriber handling.** If a subscriber's channel is full, broker must not block publishers. Options (configurable per subscription):
   - `Drop` — drop the message for that subscriber, increment counter.
   - `Block` — publisher waits (with ctx timeout).
   - `Disconnect` — unsubscribe the slow subscriber entirely.
6. **Subscription buffer size** configurable via `SubOption`.
7. **Stats:** per-topic message count, per-subscription delivered/dropped counts.

## Non-Functional Requirements

- **Thread-safe.** 1000+ publishers, 1000+ subscribers.
- **Publisher should not block** on a single slow subscriber (default behavior).
- **No goroutine leaks** after `Close()` or `Unsubscribe()`.
- **`Unsubscribe()` is idempotent.** Safe to call twice.
- **`Close()` unsubscribes everyone and closes all subscription channels.**
- **Publish ordering preserved per topic** — messages on topic T arrive at each subscriber in publish order. (Across topics, no ordering guarantee.)

## Concurrency Expectations

This is the meat of the problem. Design decisions:

- **Per-topic mutex** vs global mutex for the topic registry. Use `sync.RWMutex` over `map[string]*topic`.
- **How does a publisher deliver to N subscribers?**
  - **Option A (synchronous fan-out):** publisher goroutine iterates subscribers, does `select { case sub.ch <- msg: default: /* drop */ }`. Simple, but slow subscribers could make the publisher slow if you chose `Block` policy.
  - **Option B (async fan-out):** each topic has a dispatcher goroutine reading from a topic channel, fanning out to subscribers. Decouples publisher from delivery but adds a hop.
  - **Option C (per-subscriber goroutine):** each subscription has its own goroutine reading from a per-sub channel. Publisher pushes to each sub-channel (still non-blocking if buffered).
- Pick **one**, justify in README. I'll challenge you on the tradeoffs.
- **`Unsubscribe` race:** subscriber calls Unsub while publisher is mid-delivery. You must ensure no send-on-closed-channel panic. Patterns:
  - Never let the subscriber close its own channel. The broker closes it as part of Unsubscribe, under a lock, after removing the sub from the topic's list.
  - Or: use a `done` channel per sub and `select { case ch <- msg: case <-done: }`.

## Suggested Design (Option A skeleton)

```go
type broker struct {
    mu     sync.RWMutex
    topics map[string]*topic
    closed atomic.Bool
}

type topic struct {
    mu   sync.RWMutex
    subs map[uint64]*subscription  // keyed by sub ID for O(1) removal
}

type subscription struct {
    id       uint64
    topic    string
    ch       chan Message
    done     chan struct{}
    broker   *broker
    overflow Policy
    closeOnce sync.Once
    dropped  atomic.Uint64
}

func (b *broker) Publish(ctx context.Context, topicName string, msg Message) error {
    b.mu.RLock()
    t, ok := b.topics[topicName]
    b.mu.RUnlock()
    if !ok { return nil }  // no subscribers

    t.mu.RLock()
    subs := make([]*subscription, 0, len(t.subs))
    for _, s := range t.subs {
        subs = append(subs, s)
    }
    t.mu.RUnlock()
    // NOTE: we copy the slice so we don't hold the lock during delivery

    for _, s := range subs {
        s.deliver(ctx, msg)  // handles overflow policy
    }
    return nil
}
```

## Edge Cases

1. Subscribe to topic that doesn't exist yet — creates it lazily.
2. Publish to topic with zero subscribers — no-op, no error.
3. Unsubscribe while message is being delivered — no panic, no block.
4. `Close()` while a publisher is mid-call — publisher returns an error, doesn't panic.
5. Subscriber never reads from `Ch()` — buffer fills, drop/block/disconnect kicks in based on policy.
6. 1000 concurrent Subscribes to the same topic — no corruption of the sub list.
7. Ctx cancellation during a `Block` policy publish — returns `ctx.Err()`.
8. Subscriber goroutine panics while processing — must not kill the broker. (This is the subscriber's problem, but document it.)
9. Same subscription struct Unsubscribe'd twice — idempotent, no panic.

## Deliverables

```
solution/
├── go.mod
├── broker.go
├── topic.go
├── subscription.go
├── options.go            // SubOption functional options
├── broker_test.go
├── broker_race_test.go   // high-concurrency test
├── bench_test.go
└── README.md             // architecture diagram, policy tradeoffs, what you'd add for production
```

## Best Practices to Apply

- **Functional options** for subscription config:
  ```go
  type SubOption func(*subConfig)
  func WithBuffer(n int) SubOption { ... }
  func WithOverflowPolicy(p Policy) SubOption { ... }
  ```
- **Closed-channel signaling** for `done` / shutdown. `close(done)` is idempotent if wrapped in `sync.Once`.
- **Copy subscriber slice under the read lock, then deliver without the lock.** Never hold a topic lock while sending to a subscriber channel (deadlock waiting).
- **Monotonic subscriber IDs** (`atomic.Uint64`) — cleaner than comparing pointers for removal.
- **Accept `context.Context` on Publish** for cancellation during `Block` delivery.

## Anti-Patterns to Avoid

- ❌ Subscriber calling `close(ch)` on its own channel. Only the owner closes; broker owns.
- ❌ Holding topic lock during delivery — one slow subscriber blocks all publishers/subscribers on that topic.
- ❌ Closing a channel twice (panic). Use `sync.Once`.
- ❌ `select { case ch <- msg: default: }` without tracking drops — silent message loss.
- ❌ `for sub := range subs { go sub.deliver(msg) }` — unbounded goroutine spawn per publish. Disaster under load.
- ❌ Global broker singleton — use a constructor, inject.
- ❌ Publisher writing to `sub.ch` directly without the overflow policy layer.

## Stretch Goals

- **Wildcard topics** (`orders.*`). Use a trie or pattern-match on publish.
- **At-least-once delivery** with ACKs — subscribers call `msg.Ack()`. If no ack within timeout, redeliver. (Hard — only after you nail the basics.)
- **Persistent retention** — broker keeps last N messages per topic, new subscribers replay them.
- **Backpressure metrics** — expose Prometheus-style metrics.
- **gRPC wrapper** — put the broker behind a gRPC service.

## Self-Review Checklist

- [ ] `go test -race ./...` with 100+ publishers and 100+ subscribers
- [ ] No goroutine leak after `Close()` — verify with `runtime.NumGoroutine()` or `goleak`
- [ ] `Unsubscribe()` is idempotent (test with two calls)
- [ ] Slow subscriber doesn't slow down others (test: one sub sleeps, others still receive fast)
- [ ] Publish ordering preserved per topic (table test with sequential IDs, verify received in order)
- [ ] Overflow policies work as documented — Drop increments counter, Block honors ctx timeout
- [ ] README has a diagram of the architecture and justifies your fan-out choice
- [ ] Benchmarks: Publish throughput with 1/10/100 subscribers
