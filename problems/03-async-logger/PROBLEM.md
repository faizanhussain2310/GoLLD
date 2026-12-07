# Problem 3: Asynchronous Logger with Log Levels

**Difficulty:** ⭐⭐⭐
**Estimated time:** 90 min

---

## Context

You're building a logger for a high-throughput service. `log.Printf` is synchronous and slow because every call does I/O on the caller's goroutine. Your logger must buffer log entries and write them asynchronously, support multiple levels, multiple sinks, and shut down cleanly without losing entries.

---

## Functional Requirements

1. **Log levels:** `DEBUG < INFO < WARN < ERROR < FATAL`. Level is configurable; entries below it are dropped.
2. **API:**
   ```go
   Debug(msg string, fields ...Field)
   Info(msg string, fields ...Field)
   Warn(msg string, fields ...Field)
   Error(msg string, fields ...Field)
   Fatal(msg string, fields ...Field)  // logs then os.Exit(1) AFTER flush
   With(fields ...Field) Logger         // returns a child logger with baked-in fields
   ```
3. **Structured fields:**
   ```go
   type Field struct {
       Key   string
       Value any
   }
   func String(k, v string) Field
   func Int(k string, v int) Field
   func Err(err error) Field
   // etc.
   ```
4. **Multiple sinks.** A logger can write to N sinks (stdout, file, remote). Sinks implement:
   ```go
   type Sink interface {
       Write(entry Entry) error
       Close() error
   }
   ```
5. **Formatting.** JSON by default. Allow a pluggable formatter:
   ```go
   type Formatter interface {
       Format(entry Entry) []byte
   }
   ```
6. **Graceful shutdown:** `Close()` flushes buffered entries to all sinks, then stops the worker.

## Non-Functional Requirements

- **Non-blocking happy path.** `Info(...)` returns in microseconds — it just enqueues.
- **Bounded buffer.** Channel with fixed capacity. When full, choose a **drop policy**:
  - `DropNewest` (default) — new entries dropped, counter incremented
  - `DropOldest` — worker drops the oldest buffered entry to make room
  - `Block` — caller blocks until space (use sparingly)
- **Single writer goroutine per sink** (or one shared, fanning out). No lock contention on the hot path.
- **Correct ordering per goroutine.** Entries from the same goroutine must arrive in the order they were logged.

## Concurrency Expectations

- Producers (N goroutines) send to a buffered channel.
- Consumer (1 goroutine) reads, formats, writes to sinks.
- `Close()` closes the input channel, waits for the worker to drain, then closes all sinks.
- `Fatal` must **synchronously flush** before `os.Exit(1)` — otherwise the fatal log is lost.
- **Must pass `-race`.**

## Suggested Design

```go
type Entry struct {
    Time    time.Time
    Level   Level
    Message string
    Fields  []Field
    Caller  string  // file:line — see runtime.Caller
}

type logger struct {
    level     Level
    sinks     []Sink
    formatter Formatter
    ch        chan Entry
    drops     atomic.Uint64
    wg        sync.WaitGroup
    closeOnce sync.Once
    closed    atomic.Bool
    dropPolicy DropPolicy
    baseFields []Field  // for child loggers from With()
}

func New(opts ...Option) Logger
func (l *logger) worker() {
    for entry := range l.ch {
        buf := l.formatter.Format(entry)
        for _, sink := range l.sinks {
            _ = sink.Write(entry)  // or use buf
        }
    }
}
```

## Edge Cases

1. `Close()` called twice — no panic (`sync.Once`).
2. Logging after `Close()` — silently drop or error? (Document. Usually: drop with counter.)
3. Sink `Write` returns an error — what happens? (Usually: log to stderr, increment error counter, continue.)
4. Channel full — drop policy kicks in. Verify the counter increments.
5. `Fatal` from multiple goroutines concurrently — both must flush before exit. (Use `sync.Once` around the exit.)
6. `With(...)` called on a closed logger — safe.
7. A slow sink holds up the worker — other sinks suffer. (Stretch: per-sink goroutines.)

## Deliverables

```
solution/
├── go.mod
├── logger.go
├── entry.go
├── field.go
├── sink.go            // Sink interface, StdoutSink, FileSink
├── formatter.go       // JSONFormatter, TextFormatter
├── logger_test.go
├── bench_test.go      // benchmark Info() — target: <500ns, zero allocs on hot path (stretch)
└── README.md
```

## Best Practices to Apply

- **`With()` returns a new logger** — immutable parent. Child shares the channel and worker.
- **Use `runtime.Caller(2)`** to capture file:line (skip 2 frames: caller → logger method → Caller).
- **Preallocate the `[]byte` buffer** in the formatter; use `sync.Pool` for hot-path allocations (stretch).
- **Drop counter is `atomic.Uint64`** — incremented from producer goroutines. Read in `Stats()`.
- **Close pattern:**
  ```go
  func (l *logger) Close() error {
      l.closeOnce.Do(func() {
          l.closed.Store(true)
          close(l.ch)   // worker sees this, drains, returns
      })
      l.wg.Wait()       // wait for worker
      for _, s := range l.sinks {
          _ = s.Close()
      }
      return nil
  }
  ```

## Anti-Patterns to Avoid

- ❌ Writing to the sink directly in `Info()` — defeats the purpose.
- ❌ Unbounded channel (`make(chan Entry, 1<<30)`) — hides backpressure, blows memory.
- ❌ Calling `os.Exit` in `Fatal` **before** flushing.
- ❌ `select { case ch <- entry: default: }` without a drop counter — silent data loss.
- ❌ Sharing a `bytes.Buffer` between goroutines without sync.
- ❌ `fmt.Sprintf` on every field on the hot path — allocations. (Measure before optimizing, but know this is the first thing to profile.)
- ❌ Closing the channel from the producer side in a multi-producer design — classic "send on closed channel" panic. Producers never close.

## Stretch Goals

- **Zero-allocation hot path** using `sync.Pool` for `Entry` and buffer.
- **Per-sink goroutine** so a slow sink doesn't block the others. Each sink has its own channel; one dispatcher goroutine fans out.
- **Sampling** — for DEBUG, log 1 in N to reduce volume.
- **Rate limiting per message** — if the same message fires 10k times/sec, log every 100th with a "(suppressed 99)" suffix.
- **Context integration** — `InfoCtx(ctx, msg, fields...)` that extracts trace IDs from the context.

## Self-Review Checklist

- [ ] `go test -race ./...` with concurrent producers
- [ ] `Close()` is idempotent and drains the buffer
- [ ] `Fatal` flushes before exit (test with a mock `exit` function)
- [ ] Drop counter increments under overload
- [ ] `With()` doesn't mutate parent — test that parent fields aren't affected
- [ ] `runtime.NumGoroutine()` is the same before `New()` and after `Close()`
- [ ] Benchmark `Info()` — record ns/op and allocs/op in README
