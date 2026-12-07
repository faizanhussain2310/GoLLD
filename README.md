# Low-Level Design in Go

Design patterns, machine-coding problems and concurrency practice, all written in Go.
Aimed at engineers with roughly 1–3 years of experience preparing for LLD / machine-coding rounds.

## Repo layout

| Path | What's inside |
|---|---|
| `go-fundamentals/` | Go basics in order: structs, interfaces, pointers, errors, goroutines, channels, sync, context |
| `design-patterns/` | Creational, structural, behavioural and Go-specific patterns (worker pool, pipeline, errgroup) |
| `problems/` | 25+ classic LLD problems (rate limiter, LRU cache, parking lot, elevator, Splitwise, ATM, ...) |
| `practice/` | Food-delivery themed exercises: cart, order lifecycle, coupons, reservations, split bill |
| `guides/` | How to approach LLD, SOLID checklist, locking guides, interview tips |

## Getting started

```bash
git clone https://github.com/faizanhussain2310/GoLLD.git
cd GoLLD
go test -race ./...
```

Requires a recent Go toolchain (see `go.mod`).

## How to attempt a problem

1. **Clarify requirements** (3–5 questions) before writing code.
2. **List the nouns and verbs.** Nouns become structs, verbs become methods or interfaces.
3. **Sketch the design** briefly: structs, interfaces, data flow.
4. **Implement the core operations first**, then add extras.
5. **Make it concurrency-safe** and prove it with a test run under `-race`.
6. **Review your own solution:** what would break at scale or on edge cases?

## What interviewers usually look for

| Area | What good looks like |
|---|---|
| Requirement gathering | You ask questions instead of assuming |
| Object modelling | Clear responsibilities, no god objects |
| Patterns | Used where they help and named correctly (Strategy, Observer, State, ...) |
| Concurrency | One clear locking strategy, no data races, no deadlocks |
| Error handling | Sentinel or typed errors, checked with `errors.Is` / `errors.As` |
| Extensibility | A new behaviour needs a small change, not a rewrite |

## Go conventions used here

- Structs own their methods; avoid controller/service/repository layering for small designs.
- Interfaces are small and defined where they are used.
- Every piece of mutable shared state has a mutex (`defer mu.Unlock()`).
- Never return internal maps or slices. Return copies.
- Keep pure checks separate from state-changing operations.
- Use functional options for configurable constructors.
- Prefer composition (embedding) over inheritance-style hierarchies.

## Suggested study order

1. `go-fundamentals/` if Go is new to you
2. `design-patterns/`
3. Easier problems: rate limiter, LRU cache, parking lot, vending machine, tic-tac-toe
4. Medium: logging framework, elevator, ATM, Splitwise, task management
5. Harder: scalable cache, stock brokerage, cab booking, driver-order matching
6. `practice/` for end-to-end timed rounds
7. Read `guides/` alongside, especially `HOW-TO-APPROACH-LLD.md` and `LOCKING-GUIDE.md`

## Timing for a 45-minute round

| Minutes | Activity |
|---|---|
| 0–8 | Clarify requirements, agree scope |
| 8–33 | Core entities and operations, working code |
| 33–45 | Concurrency, edge cases, extensions, discussion |
