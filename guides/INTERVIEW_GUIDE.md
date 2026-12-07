# LLD Interview Guide

## Time Budget

```
0–8 min   Clarifying questions + verbal design
8–33 min  Code — interfaces first, then implementations
33–38 min Self-review — catch your own bugs
38–45 min Walk through code, defend decisions
```

---

## Phase 1: Clarifying Questions (must ask 3–5)

| Category | Example |
|---|---|
| Scope | "Is this single-instance or distributed?" |
| Concurrency | "How many concurrent users?" |
| Extensibility | "Should X be pluggable or hardcoded?" |
| Edge case | "What happens if the same player moves twice?" |
| Persistence | "In-memory is fine for now?" |

---

## Phase 2: Verbal Design (before touching keyboard)

State aloud:
```
"My entities are: X, Y, Z.
Public interface: [method signatures].
Shared state: [what needs a lock].
Concurrency plan: [one coordinator mutex / per-manager locks]."
```

This lets the interviewer redirect you before you waste 20 minutes on the wrong path.

---

## Non-Negotiables (fail without these)

| Requirement | Common Mistake |
|---|---|
| Pointer receivers on mutating methods | Using value receiver — mutation is silently lost |
| `sync.Mutex` on every mutable map | Forgetting → runtime panic on concurrent access |
| `defer mu.Unlock()` on every Lock | Manual unlock missed on early return |
| Sentinel errors in `var` block | Inline `errors.New` — not checkable with `errors.Is` |
| Interface defined before implementation | Writing struct first, retrofitting interface |
| Compile-time check `var _ Iface = (*Impl)(nil)` | Interface drift goes undetected |

---

## Automatic Fail Signals

- Jumps to code without clarifying questions
- Cannot explain a decision they made
- Data race in the solution
- `panic` for recoverable errors
- String comparison on errors (`err.Error() == "not found"`)
- Returning internal mutable map/slice from a query method

---

## What NOT to Penalise

- Minor syntax errors
- Not using generics
- Simple solution before optimised one
- Asking to check `sync` package docs

---

## Scoring Signal by Tier

**Minimum pass:** asks 2 questions, defines interface, no data race, sentinel errors.

**Strong pass:** asks 5 questions, full verbal design, correct lock granularity, catches own bugs in self-review, mentions how to test concurrently.

**Impressive:** state pattern / functional options used correctly, compile-time interface check, names the tradeoff they chose and why.
