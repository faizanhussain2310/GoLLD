# Online Stock Brokerage System — Design Decisions & Trade-offs

Companion to NOTES.md. Reference: [ashishps1/awesome-low-level-design (golang/onlinestockbrokeragesystem)](https://github.com/ashishps1/awesome-low-level-design/tree/main/solutions/golang/onlinestockbrokeragesystem). We implement the same structure.

---

## 1. How Stock Brokering Works

```
User → Broker (Zerodha/Robinhood) → Stock Exchange → Depository/Clearing House
```

- **Broker = middleman, not the market.** Accepts order → validates (funds/shares) → routes to exchange → gets fill → updates account. Settlement is T+1 (faked as instant in LLD).
- Broker fronts the risk: blocks money on buy placement, locks shares on sell placement.
- **The exchange is simulated** — broker-side logic (locking, validation, atomic updates, rollback) is the real problem.

### Vocabulary

| Term | Meaning |
|---|---|
| Market order | Execute at current price |
| Limit order | Execute only at your price or better |
| Fill | An execution (possibly partial) of an order |
| Order status | PENDING → EXECUTED / REJECTED / CANCELLED |
| Portfolio | Holdings: symbol → quantity |

---

## 2. Key Design Decisions

### D1: Order — interface or struct?
Reference uses abstract Order + BuyOrder/SellOrder (template method pattern). More Go-idiomatic alternative: ONE Order struct + `Side` enum. We follow the reference (subclasses with `execute()`); mention the enum alternative if interviewer probes.

### D2: Who validates?
- Option A: Order.Execute(broker) — order gets a reference back to the system (reference does this)
- Option B: Broker.PlaceOrder does validation + execution, Order is just data

Broker-driven (B) is safer for atomicity: hold the lock across check + debit + portfolio update. We implement reference-style (A) but with broker holding per-account locks so the sequence stays atomic.

### D3: Concurrency model
- **Per-account mutex, not one global mutex** (Alice's trades don't block Bob's; interviewers probe throughput)
- Danger scenario: two goroutines both pass `balance >= cost` check → double debit. One lock across check-debit-credit = one atomic operation
- **Lock ordering**: Account → Portfolio always, everywhere. Any path taking them in reverse order → deadlock
- Status transitions atomic; rejected/cancelled orders must release reservations

### D4: Market simulation — 3 levels
| Level | What | When |
|---|---|---|
| Static prices | Fixed price, instant execution | Default |
| Mutable price | `stock.UpdatePrice()` called manually by tests | **Recommended** — RWMutex, no goroutine |
| Ticker goroutine | Background price ticks | Only if asked; needs Stop()/done channel (goroutine-leak anti-pattern) |

Say: "a background goroutine calling UpdatePrice on a tick, stopped via a done channel" — saying it ≈ worth as much as building it.

### D5: Money
Never `float64`. Use `int64` paise/cents.

---

## 3. Execution Simulation — 3 Options

| Option | Flow | Use |
|---|---|---|
| **A: Instant** | PlaceOrder → validate → execute synchronously | Default for 45-min round (reference does this) |
| **B: Async fill** | PlaceOrder → reserve funds → PENDING → matcher goroutine fills → notify | If interviewer says "not instant" |
| C: Real matching engine | Price-time priority order book | Don't — different, harder problem |

**Option B essentials:**
- Reservation at placement, debit at fill, release on cancel
- Matcher goroutine: `for order := range orderCh`
- Notifier interface (observer pattern), fake in tests
- No `time.Sleep` in tests — inject delay = 0 or assert on notification channel with timeout

---

## 4. Scope Dials (clarification answers)

Every clarification = a scope-dial. Safe answer: **implement the simple version, name the extension path.**

| Clarification | Simple version | Extension path |
|---|---|---|
| Market vs limit orders | Market only | Limit needs fill condition + pending lifecycle |
| Partial fills | All-or-nothing | `filledQty` field on Order (add it now) |
| Price feed | Static + UpdatePrice method | Ticker goroutine with clean shutdown |
| Settlement | Immediate (T+0) | Settlement queue + unsettled-holdings state |

Opening move (20 sec): state all four assumptions + extensions, ask if scoped OK.

### Quantity: yes. Partial fills: no.
- **Quantity is core domain** — order without qty isn't an order. Source of the conservation invariant:
  `balance + reserved + Σ(portfolio[sym] × price)` = const (absent deposits/ticks)
- **Partial fills are decoration** — skip. "Order carries filledQty so partial fills are an extension; fills stay atomic for correctness first."

---

## 5. Ticker + Limit Orders (the goroutine version)

### Architecture: One global ticker + per-symbol books (recommended)

```
Ticker goroutine ──(1 goroutine, ticks every N ms)
    updates shared prices map (write lock)
    rings doorbell channel

Matcher goroutine ──(1 goroutine)
    on tick: read current prices, evaluate pending orders per symbol
```

Alternative (mention, don't build): **per-stock actor goroutine** owning its price + book, no locks at all, channel inbox per stock. The actor model — horizontal-scale story, but N goroutines to manage.

### Data flow

```
PLACE ORDER
    lock account → validate → RESERVE funds (not debit) → unlock
    status = PENDING → books[symbol].pendings

TICK
    ticker writes prices map, signals matcher

MATCHER (per tick)
    book := books[symbol]                 ← O(1) map lookup
    for order in book.pendings            ← traverse ONLY this symbol's orders
        buy:  price <= order.LimitPrice → fill
        sell: price >= order.LimitPrice → fill
    for fillable orders:
        lock account: reservation → debit (fail → release, REJECTED)
        lock portfolio: credit shares
        status = EXECUTED → notify

CANCEL
    remove from book.pendings → release reservation → CANCELLED
```

### Subtleties (interviewer probes)
1. **Reserve, not debit, at placement** — pending orders hold funds; two pendings can't double-spend. Account: `balance`, `reserved`; `available = balance - reserved`. Test invariant: `balance >= reserved >= 0`.
2. **Index by symbol** — a TCS tick evaluates only TCS's book, never all pending orders. Insertion-time indexing = the scale answer.
3. **Lock scope** — snapshot fillable orders under book lock, release, then do account/portfolio work. Never hold a book lock across another lock.

### Goroutine management
- `select` with `ctx.Done()` exit — no leaks
- `Close()`: drain pending orders, release all reservations (graceful shutdown story)
- Tests never wait on ticks: expose `applyPrice(PriceUpdate{...})`, call directly. One wiring test with real ticker + select/timeout.

---

## 6. Channels vs Shared State — the deep rule

### Two kinds of messages
- **Commands** ("buy 10 TCS") — must not be lost, never superseded → queue (channel)
- **Facts** ("TCS = 9850") — latest state, newer supersedes older → shared variable (map + lock), never a queue

A channel of price updates delivers stale prices as if current — matcher could fill at a price that no longer exists. Only *now* matters; queues preserve history.

### Decision table

| Flow | Nature | Choice | Why |
|---|---|---|---|
| Price updates | Fact (superseded-able) | Shared map + RWMutex (or doorbell channel, buffer 1) | Stale updates are worthless |
| Order commands | Command (must-not-lose) | Buffered channel, block-when-full | Backpressure + burst absorption |
| Notifications | Best-effort event | Buffered + `select`/`default` drop | Slow consumer must never stall matcher |

### Buffered vs unbuffered
- **Unbuffered = rendezvous** — send blocks until receiver ready. Natural backpressure.
- **Buffered = decoupled queue** — absorbs rate mismatches. Buffer size = capacity decision: too small → block anyway; too big → hide sustained mismatch until OOM.
- Notification drop pattern (never `len(ch)`):
```go
select {
case b.notifyCh <- ev:
default: // queue full — drop/log, NEVER block matching
}
```

One-liner: **Queue the commands, share the state.**

---

## 7. Interview Traps

1. Double-selling shares (two sells of same shares) — need share locking/reservation, not just qty check
2. `float64` for money — instant credibility loss
3. No rollback — debit succeeds, portfolio update fails, money vanished
4. Global mutex — works, but be ready to defend or fix with per-account locks
5. Status mutated without lock — torn reads on order history
6. Returning internal maps — portfolio holdings escaping the lock (return copies)

---

## 8. Interview Plan (8 / 25 / 12 min)

1. Clarify + state assumptions with extension paths (8 min)
2. Structs: User, Account, Portfolio, Stock, Order(+Status), BuyOrder/SellOrder, StockBroker; PlaceOrder/CancelOrder with per-account lock + rollback (25 min core)
3. Order history, portfolio snapshot (deep copies), tests (12 min)

### Verbal summary (memorize)
> "One ticker goroutine updates a shared prices map and rings a doorbell; one matcher goroutine evaluates pending orders indexed by symbol, so a TCS tick only touches TCS orders. Placement reserves funds synchronously; matching converts reservations to debits and credits the portfolio; cancellation releases the reservation. All goroutines exit on context cancellation and Close drains pending orders. Tests inject prices directly instead of sleeping on ticks."
