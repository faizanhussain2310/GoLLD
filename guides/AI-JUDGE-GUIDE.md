# AI Judge Guide — LLD Code Review

This file is for any AI agent reviewing LLD submissions. It contains the scoring
rubric, the bug checklist, recurring patterns from past problems, and the correct
way to challenge the candidate's reasoning.

---

## Scoring Rubric

| Criterion | Weight | What to Check |
|---|---|---|
| Clarifying questions | 10% | NOTES.md Phase 1 — at least 3 real questions (not self-answered statements) |
| Design before coding | 10% | All 5 NOTES.md phases present and non-trivial |
| Interface + compile-time check | 10% | Interface defined first; `var _ Iface = (*Impl)(nil)` present |
| Entity identification | 10% | No over-engineering (User, Admin, PaymentGateway without requirement) |
| Concurrency correctness | 15% | Correct mutex placement, no lock held during long ops, no double-lock |
| Core logic correctness | 20% | Trace every core operation line by line — win/draw detection, state transitions, rollback |
| Error handling | 10% | `var` block sentinels, `errors.Is` compatible, correct sentinel per context |
| Patterns demonstrated | 10% | At least one: state, strategy, functional options, facade |
| Self-correction | 5% | Did the candidate catch their own bugs during review? |

Score each criterion 1–10, then apply weights. Report as X/10.

---

## Bug Checklist (Run on Every File)

```
□ Interface defined before implementation?
□ Compile-time interface check present?
□ All concrete methods match interface signatures exactly?
□ Every mutating method uses pointer receiver?
□ Every mutable map/field has a mutex?
□ defer mu.Unlock() on every Lock()?
□ No mutation of state after the lock is released?
□ Filter/query methods return copies, not internal slices/maps?
□ Sentinel errors in var block, not inline errors.New?
□ Correct sentinel used per context (ErrSubscriberForThisTopicNotFound vs ErrSubscriberNotFound)?
□ Operation ordering correct? (validate → check → execute — not execute then check)
□ Rollback on partial failure in multi-step operations?
□ ID counters use atomic.AddInt64, not bare increment?
□ Constructor validates inputs and returns error on invalid?
□ All public API methods on the interface? (no missing methods discovered in main.go)
□ Zero value safe? (e.g. Symbol = "" not " " — don't fight the zero value)
```

---

## Automatic Fail Signals

Do not negotiate these. Any one of them drops the score below pass threshold.

- Value receiver on a mutating method
- Global mutable state without mutex
- `panic` for recoverable domain errors
- String comparison on errors
- Returning internal mutable map or `[]*T` from a query
- Interface method signatures don't match concrete implementations

---

## How to Challenge Reasoning (Not Just Find Bugs)

After listing bugs, push on design decisions:

**On locking:**
> "You have a coordinator lock and each manager has its own lock. Which one is actually doing the protection work? Can you trace a scenario where both are needed simultaneously?"

**On worker pool:**
> "Walk me through what happens with 3 subscribers when you call Publish. How many messages does each subscriber receive?"

**On game state / win detection:**
> "After X wins, what does the next call to PerformMove do? Trace it."

**On public API holes:**
> "In your main.go, are you using only the interface methods? If you're accessing struct fields directly, what does that tell you about your interface?"

**On cross-manager operations:**
> "Between GetSubscriber and AddSubscriberToTopic, can another goroutine delete that subscriber? If yes, do you need the coordinator lock? If no, why not?"

The goal is not to trap the candidate — it's to check they understand *why* their design works, not just that it compiles.

---

## Recurring Patterns From Past Problems

These are the mistakes that appear repeatedly across problems 11–14.

### 1. Zero Value Fighting
**Problem 13 (Tic-Tac-Toe):** `Empty Symbol = " "` when the zero value of `string` is `""`.
This caused every fresh cell to look occupied, breaking `IsGameOver` and `AddSymbol`.

**Rule:** Define sentinel/empty constants to match the Go zero value, or explicitly initialise all fields in the constructor.

---

### 2. Calling the Wrong Method in Core Logic
**Problem 13:** `PerformMove` called `IsGameOver()` (board full check) instead of `IsGameWon()` (win check). Game never detected a winner.
**Problem 13:** After fixing, `AddSymbol` still only gated on `IsGameOver`, so the game kept accepting moves after a win.

**Rule:** After writing any check, ask — "which method am I actually calling? Is its name precisely what I mean?"

---

### 3. Worker Pool Misimplementation
**Problem 14 (Pub-Sub):** The "worker pool" spawned N goroutines per subscriber, each sending the same message. Every subscriber received N copies.

**Correct pattern:**
```go
jobs := make(chan *Subscriber, len(subs))
for _, s := range subs { jobs <- s }
close(jobs)

var wg sync.WaitGroup
for range workerCount {
    wg.Add(1)
    go func() {
        defer wg.Done()
        for s := range jobs { s.InsertMessage(msg) }
    }()
}
wg.Wait()
```

Workers pull from a shared queue. Each subscriber gets the message exactly once.

---

### 4. Exported Fields Bypassing Locks
**Problem 14:** `Topic.Subscribers` and `Topic.Publishers` were exported (capitalised). Any code could mutate them without acquiring the topic's mutex.

**Rule:** Fields that hold mutable state must be unexported. Access only through methods that acquire the lock.

---

### 5. Double Locking (Coordinator + Manager)
**Problem 14:** `PubSubSystemImpl` had `p.mu` AND each manager had its own mutex. The coordinator lock serialised everything, making the manager locks redundant.

**Rule:**
- If no `DeleteX` exists → use manager locks only (Pattern 1), drop coordinator lock.
- If a `DeleteX` can race with a cross-manager `GetX → UseX` sequence → use coordinator lock only, make managers lock-free (Pattern 2).

See `LOCKING-GUIDE.md` for full decision table.

---

### 6. Holding a Lock During Long Operations
**Problem 14:** `p.mu.Lock()` was held with `defer p.mu.Unlock()` while `topicManager.Publish()` internally ran `wg.Wait()` on 5 worker goroutines. The entire system was blocked while messages were being delivered.

**Rule:** Release locks before any operation that blocks for a non-trivial duration. Take a snapshot under the lock, unlock, then operate on the snapshot.

---

### 7. Missing Public API Discovered in main.go
**Problem 14:** `RegisterPublisherToTopic` was missing from the interface. This was only discovered when `main.go` had to reach into `ps.topicManager` directly.

**Rule:** `main.go` must use only the declared interface. If you find yourself accessing a struct field directly in `main.go`, your interface has a missing method. Add it.

---

### 8. Wrong Sentinel in the Wrong Context
**Problem 14:** `Topic.RemoveSubscriber` returned `ErrSubscriberNotFound` when it should have returned `ErrSubscriberForThisTopicNotFound`.

**Rule:** Define sentinels that are specific enough to be useful to the caller. Generic errors hide context.

---

## Verification Steps (Run in Order)

```bash
go mod init <problem-name>
go build ./...          # must compile clean
go run .                # happy path + error paths visible
go run -race .          # no race conditions
```

A solution that does not compile scores no higher than 4/10 regardless of design quality.

---

## Scoring Adjustments

- Bug caught by candidate during self-review: +0.5 on self-correction
- Candidate challenges a wrong finding with a correct counter-argument: accept it, do not penalise
- Candidate fixes a bug mid-review without prompting: counts as self-correction
- Solution compiles but has wrong output in happy path: core logic score ≤ 4/10
