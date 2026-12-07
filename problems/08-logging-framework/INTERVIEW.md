# Design a Logger — Online LLD Round (1 YOE)

## 0–5 min: ASK
1. "Library/framework for an app, or a centralized log aggregation service?" → in-process framework
2. "Config at startup only, or changeable at runtime?"

Assume: levels DEBUG→FATAL, multiple destinations, one global min level.
Cut: network transport, log rotation, structured/JSON fields (mention, don't build).

## 5–15 min: TYPE entities
```go
type LogLevel string // DEBUG INFO WARNING ERROR FATAL

type Log struct {
    ID string; Level LogLevel; Message string; Timestamp time.Time
}

// Strategy pattern: the whole extensibility answer lives here
type OutputDestination interface{ Log(*Log) error }
// impl: ConsoleOutput, FileOutput
```
Say: "Destinations are a strategy — new sink = new type, zero core changes."

## 15–35 min: TYPE the core (3 decisions)

**1. Level filter (most-probed feature):**
```go
func (lm *LogManager) LogMessage(msg string, lvl LogLevel) {
    if rank(lvl) < rank(lm.minLevel) { return } // drop early
    ...
}
```
Say: filter BEFORE creating the log object — dropped logs cost one comparison.

**2. Singleton via sync.Once:**
```go
var (
    instance *LogManager
    once     sync.Once
)
func GetInstance(dests []OutputDestination, minLevel LogLevel) *LogManager {
    once.Do(func() { instance = newLogManager(dests, minLevel) })
    return instance
}
```
Why singleton (they WILL ask): one shared config + single write-ordering point.
Why sync.Once and not a mutex+nil-check: once is atomic, lazy, and idiomatic;
double-checked locking is a Java habit.

**3. Fan-out without holding the lock:**
```go
// 1. short lock: store in map, unlock
// 2. no lock: for each destination → dest.Log(log)
```
Say: "Destination I/O (file, network, DB) must NEVER run under the logger
lock — one slow sink would freeze every goroutine logging anything."
Error isolation: `_ = dest.Log(log)` — logging must never panic the app;
production version sends failures to a fallback sink.

## 35–45 min: TALK extensions
- **Async logging:** channel + one writer goroutine (share memory by
  communicating) — LogMessage becomes non-blocking; buffered channel,
  drop-oldest on overflow, flush on shutdown
- **Log rotation:** size/date-based file switcher as another OutputDestination
- **Structured logging:** Log gets Fields map[string]any → JSON sink
- **Per-module levels:** config map[module]LogLevel instead of one global

## Follow-up: "search logs given a word"

Write the 5-line version:
```go
func (lm *LogManager) SearchLogs(word string) []*Log {
    lm.mu.RLock(); defer lm.mu.RUnlock()
    // scan all logs, strings.Contains (case-insensitive) on Message
}
```
Say: "Linear scan, fine in-memory. Real systems ship logs to a store whose
job is search — I would not index inside the logger."

Push-back ladder ("millions of logs?"):
1. Inverted index map[word][]logID — fast search, but slows the WRITE path
2. The real answer: search belongs in the sink (Elasticsearch), not the app
Killer line: "Every index I add in-process makes logging slower — logging is
write-path-critical, search is not. Search is a DESTINATION, not a logger method:
an ES-backed OutputDestination plugs into the strategy pattern already built,
zero core changes."
Edge case to volunteer: search respects the level filter (skip dropped logs).


## 45–55 min: HLD (only if they ask)
```
App → Logger (in-process) → Console / File / Network sink
Network sink → log collector (Kafka) → storage (ES/S3) → search
```
Say: this round is the in-process part; aggregation/retention is a
different problem.

## Don't
- No level filter = instant reject probe failed
- Don't do I/O while holding the logger lock
- Don't justify singleton with "it's a best practice" — say shared config
  + write ordering
- Don't return internal *Log pointers if probed (snapshot pattern)
