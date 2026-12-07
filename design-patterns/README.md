# Design Patterns in Go

## Are Go patterns different from classic OOP patterns?

**Yes and no.**

The *intent* of every classic GoF pattern still applies in Go — the problems they solve (object creation flexibility, decoupling, extensibility) are universal. What changes is the **mechanism**, because Go lacks:

- Classes and inheritance → replaced by **structs + composition**
- Abstract classes → replaced by **interfaces**
- Method overloading → replaced by **multiple methods or functional options**
- Generics (before 1.18) → replaced by **interfaces or code generation**

As a result, some patterns become trivial (Strategy = just pass a func), some disappear (Abstract Factory collapses into a factory func), and some are entirely new (Functional Options, Pipeline, Worker Pool, Fan-out/Fan-in).

---

## Pattern Categories

### Creational — how objects are created

| Pattern | Go equivalent | Complexity |
|---|---|---|
| Singleton | `sync.Once` + package var | ⭐ |
| Factory Method | constructor func or interface method | ⭐⭐ |
| Abstract Factory | interface returning interfaces | ⭐⭐⭐ |
| Builder | method chaining or functional options | ⭐⭐ |
| Functional Options | Go-specific, idiomatic builder | ⭐⭐ |
| Prototype | `Clone()` method or struct copy | ⭐ |

### Structural — how objects are composed

| Pattern | Go equivalent | Complexity |
|---|---|---|
| Adapter | wrapper struct implementing target interface | ⭐⭐ |
| Decorator | struct wrapping another struct with same interface | ⭐⭐ |
| Proxy | same shape as decorator; different intent | ⭐⭐ |
| Composite | recursive struct with children of same interface | ⭐⭐⭐ |
| Facade | struct that hides a complex subsystem | ⭐ |
| Flyweight | `sync.Pool` or shared immutable structs | ⭐⭐ |
| Bridge | interface + separate implementation hierarchy | ⭐⭐⭐ |

### Behavioral — how objects communicate

| Pattern | Go equivalent | Complexity |
|---|---|---|
| Strategy | interface or function type | ⭐ |
| Observer | callback list or channel fan-out | ⭐⭐ |
| Iterator | for-range or `func() (T, bool)` closure | ⭐ |
| Command | function value or struct with `Execute()` | ⭐⭐ |
| Chain of Responsibility | middleware chain (HTTP middleware is this) | ⭐⭐ |
| Template Method | embedding + hook interfaces | ⭐⭐ |
| State | interface with one impl per state | ⭐⭐⭐ |
| Mediator | central broker struct | ⭐⭐⭐ |

### Go-Specific Concurrency Patterns

| Pattern | Purpose | Complexity |
|---|---|---|
| Worker Pool | bounded goroutine concurrency | ⭐⭐ |
| Pipeline | stage-by-stage data transformation | ⭐⭐⭐ |
| Fan-out / Fan-in | parallel work + result merging | ⭐⭐⭐ |
| Publish/Subscribe | event-driven decoupling | ⭐⭐⭐ |
| errgroup | parallel tasks with first-error cancellation | ⭐⭐ |
| singleflight | deduplicate concurrent identical calls | ⭐⭐ |
| Done Channel / Context | cancellation propagation | ⭐⭐ |

---

## Index

```
01-creational/
  01-singleton.go
  02-factory.go
  03-abstract-factory.go
  04-builder.go
  05-functional-options.go
  06-prototype.go

02-structural/
  01-adapter.go
  02-decorator.go
  03-proxy.go
  04-composite.go
  05-facade.go
  06-flyweight.go

03-behavioral/
  01-strategy.go
  02-observer.go
  03-iterator.go
  04-command.go
  05-chain-of-responsibility.go
  06-template-method.go
  07-state.go

04-go-specific/
  01-worker-pool.go
  02-pipeline.go
  03-fan-out-fan-in.go
  04-errgroup.go
  05-singleflight.go
  06-done-channel.go
```

---

## The Golden Rules of Patterns in Go

1. **Prefer interfaces over abstract base classes.** An interface in Go is implicit — any type satisfying the method set implements it. No `implements` keyword.
2. **Prefer composition over inheritance.** Embed structs, not extend classes.
3. **Small interfaces win.** `io.Reader` has 1 method. `io.ReadWriter` has 2. Design at the call site.
4. **Functions are first-class citizens.** Strategy, Command, Iterator can often just be a `func` — no interface needed unless you need multiple methods or state.
5. **Concurrency patterns are first-class in Go.** Channels and goroutines give you Pipeline, Fan-out/Fan-in, Worker Pool idiomatically. These don't exist in classic GoF.

---

## How to Read This Folder

Each `.go` file contains:
1. **Classic definition** — what the GoF book says
2. **Go adaptation** — how it differs or simplifies
3. **Working code** — complete, runnable example
4. **Tradeoffs** — when to use, when NOT to use
5. **Real-world analogy** — where you've seen this in stdlib or popular Go projects

Read them in order. The concurrency patterns in `04-go-specific/` build on the structural ones in `02-structural/`.
