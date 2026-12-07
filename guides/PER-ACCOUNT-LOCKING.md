# Per-Account Partitioned Locking (Option B)

The production-grade upgrade from a single coordinator lock. Use as a stretch goal
in machine coding rounds — after the single-lock version compiles and passes
`go run -race .` with green tests.

---

## When to Use

- Single coordinator lock (Pattern 2 in LOCKING-GUIDE.md) is done and verified
- 15+ minutes remaining in the round
- Interviewer pushes on scale/throughput: "how does this perform under load?"

Default in a timed round is still the single coordinator lock. Describing this
pattern out loud scores almost as much as implementing it.

---

## The Key Insight (say this in the interview)

> "All mutable state partitions by account, except stock quotes. Funds, holdings,
> and order history are per-account — two different accounts never contend. So
> PlaceOrder locks only the account involved; different accounts run fully in
> parallel. Stock quotes are read-mostly and get a separate RWMutex."

---

## Structure

```go
type StockBrokerageImpl struct {
    accountLocks map[int64]*sync.Mutex      // one lock per account
    locksMu      sync.Mutex                 // guards accountLocks map itself
    users        map[int64]*User            // guarded by locksMu + account lock
    portfolio    map[int64]map[string]int64 // account-partitioned
    history      map[int64][]Order          // account-partitioned

    stocksMu sync.RWMutex                   // read-mostly: quotes
    stocks   map[string]*Stock
}
```

## Get-or-Create the Account Lock

```go
// lockAccount acquires the account's lock and returns the unlock
// function so callers can defer it.
func (s *StockBrokerageImpl) lockAccount(id int64) func() {
    s.locksMu.Lock()
    lk, ok := s.accountLocks[id]
    if !ok {
        lk = &sync.Mutex{}
        s.accountLocks[id] = lk
    }
    s.locksMu.Unlock()

    lk.Lock()
    return lk.Unlock
}
```

## PlaceOrder Under the Account Lock

```go
func (s *StockBrokerageImpl) PlaceOrder(accountId int64, symbol string, qty int64, orderType OrderType) (int64, error) {
    unlock := s.lockAccount(accountId)
    defer unlock()

    // everything per-account is now atomic — different accounts run in parallel
    s.stocksMu.RLock()          // quote read is cheap, read-mostly lock
    stock, ok := s.stocks[symbol]
    s.stocksMu.RUnlock()
    if !ok {
        return -1, ErrStockNotFound
    }
    // ... funds + holdings + history, all under the account lock only
}
```

---

## The Six Rules (must be able to state these)

1. **Map-of-locks needs its own guard** — `locksMu` protects `accountLocks`.
   The classic mistake is racing on `accountLocks[id]` while lazily creating
   the lock. Grab `locksMu`, get-or-create the lock, release `locksMu`, then
   acquire the account lock.
2. **Registration also needs `locksMu`** — inserting into `users` and
   `accountLocks` maps must be atomic.
3. **Every account-touching method goes through `lockAccount`** — Deposit,
   Withdraw, GetPortfolio, GetOrderHistory, PlaceOrder. One missed method = race.
4. **Stock quotes are a separate partition** with `sync.RWMutex` — PlaceOrder
   only reads them, briefly, under RLock.
5. **Order IDs stay `atomic.AddInt64`** — global counter shared across
   partitions.
6. **No cross-account operations** — a transfer between accounts or a global
   audit log breaks the partitioning. If the requirements have no such
   operation, say so explicitly — that is what justifies the design.

---

## Trade-offs

| | Single coordinator lock | Per-account locks |
|---|---|---|
| Correctness effort | trivial | must nail locksMu + every code path |
| Throughput | all writes serialize | accounts run in parallel |
| Cross-account ops | free | breaks — needs global lock |
| Time to implement | minutes | 15-20 min |
| Interview risk | none | subtle race if rushed |

The refactor from Pattern 2 is mechanical if managers are already lock-free:
move each manager's map into the facade (or keep managers lock-free), wrap every
public method with `lockAccount`, and replace the coordinator lock with the
quotes RWMutex.

---

## Interview Soundbite

> "My default is one coordinator lock because PlaceOrder is a transaction —
> funds, holdings, and history must move together. If throughput matters, the
> state is account-partitioned, so I'd shard locks by account ID; quotes are
> read-mostly and get an RWMutex. The cost is that any future cross-account
> operation needs special handling — none exists in these requirements."
