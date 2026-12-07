# LLD Practice Problems (Go) — for 1 YOE Backend Engineer

This folder contains a curated set of Low-Level Design problems in increasing difficulty. Each problem has its own folder with a `PROBLEM.md` describing:

- **Functional Requirements** — what the system must do
- **Non-Functional Requirements** — scale, concurrency, latency
- **Concurrency Expectations** — every problem requires concurrent-safe implementation
- **Suggested Interfaces** — starting point (you can deviate with justification)
- **Edge Cases** — things interviewers love to probe
- **Deliverables** — what files/tests to produce
- **Stretch Goals** — if you finish early

---

## How to Use This

1. Pick a problem. Read `PROBLEM.md` carefully — **clarify requirements before coding**, just like in a real interview.
2. Spend 5–10 min on a rough design: structs, interfaces, data flow. Write it down as a comment at the top of your file.
3. Implement it. Put your solution in `solution/` inside the problem folder.
4. Write tests — **at minimum, one concurrent test with `-race`**.
5. Come back to me with the solution + your own self-review. I'll act as the interviewer: poke holes, suggest improvements, compare to a reference.

---

## What Interviewers Evaluate (1 YOE bar)

| Dimension | What they want to see |
|---|---|
| **Requirement gathering** | You ask clarifying questions. You don't assume. |
| **Object modeling** | Structs have clear responsibility. No god objects. |
| **Interfaces** | Small interfaces (1-3 methods). Defined on the consumer side. |
| **Concurrency safety** | Correct use of `sync.Mutex`, `sync.RWMutex`, channels, `atomic`. No data races. |
| **Error handling** | Sentinel errors or typed errors. No silent swallowing. Wrap with `%w`. |
| **Testability** | Code is unit-testable. Dependencies injected, not constructed inside methods. |
| **Code hygiene** | Zero values work where possible. No globals. Small functions. |
| **Graceful shutdown** | Anything long-running has `Close()` / `Stop()` that drains work and stops goroutines. |

---

## Go Best Practices (apply to every problem)

### Concurrency

1. **Always run `go test -race`.** If it's not race-clean, it's not done.
2. **Don't leak goroutines.** Every `go func()` must have a clear exit path — `context.Done()`, a closed channel, or a `stop` signal.
3. **Use `sync.RWMutex`** when reads ≫ writes (caches, registries). Use plain `sync.Mutex` otherwise — RWMutex has overhead.
4. **Prefer channels for handoff, mutex for shared state.** Rob Pike: *"Don't communicate by sharing memory; share memory by communicating."* But a map guarded by a mutex is often simpler than a channel-based actor.
5. **`defer mu.Unlock()` immediately after `mu.Lock()`** unless you have a measured reason not to. Forgetting unlock on error paths is a top-5 Go bug.
6. **Never hold a lock across a channel send/receive or an I/O call.** That's a deadlock waiting to happen.
7. **`sync.Once` for one-time init.** Don't roll your own with flags.
8. **`atomic` only for counters and flags.** For anything structural (maps, slices), use a mutex.

### API Design

9. **Accept interfaces, return structs.** Except constructors — they return concrete types.
10. **Constructors return `(T, error)` if they can fail**, else just `T` or `*T`.
11. **Context is the first parameter** for anything that blocks, does I/O, or could be cancelled: `func (s *Service) Do(ctx context.Context, ...) error`.
12. **Exported = intentional.** Lowercase unless you have a reason to export.

### Errors

13. **Sentinel errors** (`var ErrNotFound = errors.New("not found")`) for expected cases callers check with `errors.Is`.
14. **Typed errors** when you need to carry fields: `type RateLimitError struct{ RetryAfter time.Duration }`. Check with `errors.As`.
15. **Wrap when adding context**: `fmt.Errorf("get user %s: %w", id, err)`. Never `fmt.Errorf("%v", err)` — that loses the chain.

### Testing

16. **Table-driven tests** for pure logic.
17. **Concurrent tests** with `sync.WaitGroup` + `-race` for anything with goroutines or locks.
18. **`t.Parallel()`** on independent tests.
19. **Use `testify/require`** for fatal assertions, `testify/assert` for non-fatal. (Or stdlib — your call, but be consistent.)

---

## Anti-Patterns to Avoid (I will call these out)

| Anti-Pattern | Why it's bad | Fix |
|---|---|---|
| `len(ch) > 0` to check if channel has data | Race condition — value can be drained between check and receive | Use `select` with `default` |
| `go func(){ ... }()` with no cancellation | Goroutine leak | Pass `ctx` or a `done` channel |
| `sync.Mutex` embedded as exported field | Callers can misuse | Keep it unexported |
| Returning internal slices/maps from a locked method | Caller mutates without the lock | Return a copy, or a read-only view |
| `time.Sleep` in tests | Flaky | Use channels / `sync.WaitGroup` / `testify/eventually` |
| Global state (`var cache = ...`) | Untestable, hidden dependencies | Inject via constructor |
| `panic` for recoverable errors | Crashes the process | Return `error` |
| Value receiver when mutating | Silent bug — mutation is lost | Pointer receiver for anything mutating |
| `defer` inside a `for` loop for per-iteration cleanup | Defers accumulate until function returns | Extract loop body into a function |
| Using `len(chan)` to size a buffer | Misleading — this is current count, not capacity | Use `cap(chan)` |
| Local variable inside `sync.Once.Do` closure that outer code needs | The value is lost — closure scope | Assign to outer struct field |
| Forgetting `wg.Add(1)` before `go func()` | Race between `Add` and `Wait` | Always `wg.Add` **before** `go` |

---

## Recommended Order

1. **01-rate-limiter** — warmup. Tests mutex basics, time handling.
2. **02-lru-cache** — classic. Doubly-linked-list + map, RWMutex, TTL.
3. **03-async-logger** — producer/consumer, graceful shutdown.
4. **04-pubsub** — fan-out, subscriber lifecycle, slow-subscriber handling.
5. **05-parking-lot** — OOP modeling + concurrency at the slot-allocation layer.

Do them in order. Each builds on lessons from the previous.

---

## Workflow

```
cd problems/01-rate-limiter
# read PROBLEM.md
mkdir solution && cd solution
go mod init ratelimiter
# write code
go test -race -v ./...
# come back to me for review
```

---

Ready when you are. Start with `01-rate-limiter/PROBLEM.md`.
