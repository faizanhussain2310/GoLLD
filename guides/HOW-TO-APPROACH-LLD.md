# How to Approach Any LLD Problem

## Time Budget

| Phase | Time |
|---|---|
| Clarifying questions | 5 min |
| Verbal design (entities, API, concurrency) | 3 min |
| Code core flow | 25 min |
| Extensibility (strategy pattern) | 5 min |
| Self-review + edge cases | 7 min |

**Total: 45 min. Code starts at minute 8.**

---

## Phase 1 — Clarifying Questions

Ask 3–5. Don't start coding before this.

```
- Scope: "Should I handle X or assume it's out of scope?"
- Concurrency: "Single instance? How many concurrent operations?"
- Extensibility: "Should pricing/allocation be pluggable?"
- Edge case: "What happens on invalid input / duplicate / full?"
- Persistence: "In-memory is fine for this round?"
```

---

## Phase 2 — Verbal Design

Start with **verbs**, not nouns. The verbs are your core operations.

```
"Park(vehicle) → ticket"
"Leave(ticket) → receipt"
"Availability() → counts"
```

From the operations, derive the minimum entities needed. Then state your concurrency plan before touching the keyboard.

---

## Phase 3 — Code Order (stick to this)

```
1. errors.go         — sentinel errors first
2. Interface         — define the contract
3. Core structs      — entities with fields + mutex
4. Constructors      — NewX() with validation
5. Core operations   — the 2–3 methods that matter most
6. Strategy pattern  — one extensibility point
7. main.go           — wire it up, use only public API
```

---

## Phase 4 — Self-Review Checklist

Run through this before handing over:

```
□ Every mutating method has a pointer receiver?
□ Every mutable map has a mutex?
□ defer mu.Unlock() on every Lock()?
□ No mutation after lock is released?
□ Query methods return copies, not internal slices/maps?
□ Sentinel errors in var block?
□ Constructor validates inputs?
□ All public API methods are on the interface?
□ Compile-time interface check present?
```

---

## What to Cut (YAGNI)

If it's not in the core operation flow, delete it:

- `User`, `Admin`, `PaymentGateway` — unless explicitly required
- CRUD on every entity — implement only what the operations need
- Factory classes, Repository classes — Go doesn't need them
- More than one extensibility point — one strategy pattern is enough

---

## The 3-Question Filter

Before adding anything, ask:
1. Is this part of the core flow?
2. Does this fix a correctness issue?
3. Does this demonstrate extensibility thinking?

If no to all three — cut it.
