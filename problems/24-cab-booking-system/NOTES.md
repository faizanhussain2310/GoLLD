# Cab Booking System — LLD Round Plan (1 YOE)

**NOT the same as car rental.** Car rental: pick a car for future dates (interval overlap). Cab booking: match a nearby driver to a rider NOW (geo search + ride state machine). Say this distinction out loud if the problem statement is ambiguous — asking "is this Uber-style (on-demand) or Zoomcar-style (reservation)?" is itself a point-scorer.

**Interview flow (60 min):** 5 min requirements → 12 min entities + state machine → 18 min matching + nearby search → 10 min concurrency → 10 min HLD → 5 min ext.

---

## Phase 1 — Requirements (state assumptions)

**Functional:**
- Rider books a cab at current location; system matches a nearby available driver
- Driver goes online/offline; accepts/declines a ride
- Ride lifecycle: requested → driver-assigned → ongoing → completed/cancelled
- Fare calculated at completion (distance × rate + surge multiplier)
- Ride history for rider and driver

**Non-functional:**
- No double-assignment: one driver, one active ride max
- Matching under a second
- Correctness over fairness: two riders can't get the same driver

**Out of scope (say it):** real GPS ingestion pipeline, multiple stops, pool/rideshare, scheduling rides for later, ratings/payments gateway internals.

---

## Phase 2 — Entities

```
Rider    { id, name, currentLocation }
Driver   { id, name, car, status (OFFLINE/AVAILABLE/ON_RIDE), location, activeRideID }
Ride     { id, riderID, driverID, status, pickup, drop, distance, fare,
           createdAt, stages: requested→accepted→started→completed|cancelled }
Location { lat, lng }
Cab      { id, type (MINI/SEDAN/SUV), plate }
Fare     { base, perKm, perMin, surgeMultiplier }
```

**The entity that matters most: Driver.status.** Almost every bug in this problem is "assigned a driver who was already on a ride." The state machine guards it.

**Ride state machine (draw this):**

```
REQUESTED ──accept──▶ ONGOING ──complete──▶ COMPLETED
    │                                        (fare computed here)
    ├─cancel──▶ CANCELLED
    └─timeout/no driver──▶ CANCELLED
```

State transitions must be validated — a cancelled ride can't be completed, a completed ride can't restart. Central `transition(newStatus) error` method.

---

## Phase 3 — The hard part: nearby driver search + matching

```
func (svc *MatchingService) RequestRide(riderID, pickup, drop) (*Ride, error)
```

Steps:
1. Filter drivers: status == AVAILABLE
2. Geo filter: within radius of pickup (say 5 km)
3. Rank: nearest first (or nearest × rating)
4. Atomically: driver.status = ON_RIDE, create Ride{ONGOING}

**Geo search — the graded answer:**

- Naive: scan all available drivers, compute distance, filter — O(n). Say "fine up to a few thousand drivers; that's where I'd start."
- If probed for scale: grid/geohash buckets → only check the buckets within the radius; or quadtree (split map recursively, prune far cells). **Never say "store lat/lng and scan" without acknowledging it's the naive baseline.**

Distance: haversine formula for real geo. In-memory version can use Manhattan/euclidean on a grid — say the simplification out loud.

**Concurrency on assignment — the make-or-break:**

Two riders request simultaneously, both see driver #7 as the nearest available. Fix, in the answer order interviewers expect:

```go
type Driver struct {
    status DriverStatus
    // ...
}

func (svc *MatchingService) assign(d *Driver, ride *Ride) error {
    d.mu.Lock()
    defer d.mu.Unlock()
    if d.status != Available {
        return ErrDriverUnavailable  // second rider loses, retries with next driver
    }
    d.status = OnRide
    return nil
}
```

- **Check-and-set on driver status, under the driver's own lock** — this is the unit of atomicity
- Loop: try nearest, if taken, try next nearest — contention resolves naturally
- If probed: compare-and-swap / `UPDATE drivers SET status='ON_RIDE' WHERE id=? AND status='AVAILABLE'` (optimistic, DB-enforced) — one line for the same guarantee

---

## Phase 4 — Concurrency (full picture)

- **Driver registry lock** (availableDrivers map): guards the lookup structure only, never held during matching or I/O
- **Per-driver lock or CAS**: the double-assignment guard (above)
- **Ride transitions**: rides map lock + valid-transition check inside
- **Driver location updates**: hot path (every few seconds per driver). If probed: separate RWMutex map, or channel-per-driver, or atomic snapshot swap. Say "location writes must never block the booking path — they're best-effort reads."

---

## Phase 5 — Fare & surge

```
fare = (base + perKm*dist + perMin*time) * surgeMultiplier
```
- Surge: count of riders vs available drivers in a zone. Keep it a multiplier field — say "surge is a pricing policy; I'd keep it behind a FareStrategy so it can change without touching the ride flow."
- Strategy pattern answer lives here (FareCalculator interface: normal, surged, night).

---

## Phase 6 — Public APIs

```go
RegisterRider(name) (*Rider, error)
RegisterDriver(name, cab) (*Driver, error)
SetDriverOnline(driverID) / SetDriverOffline(driverID)
UpdateDriverLocation(driverID, lat, lng)
RequestRide(riderID, pickup, drop) (*Ride, error)  // matching happens here
AcceptRide(driverID) — only if using async offer model
StartRide / CompleteRide(rideID) (fare, error)     // fare computed here
CancelRide(riderID, rideID) error
GetRideHistory(riderID) []*Ride
```

---

## HLD (last 10 min)

```
Rider App ─┐                        ┌─ Driver App ─┐
           ▼                        ▼              │
        API Gateway ──► Auth                          │
           │                                        │
     ┌─────┴────────┬───────────────┐               │
  Rider svc     Matching svc     Driver svc ◄───────┘
     │              │               │
     │         location store    driver state DB
     │         (Redis geo /     │
     │          in-mem grid)    │
     ▼              ▼           ▼
  Rides DB ◄── events (Kafka): ride.requested, ride.completed
                    │
              Notification svc (push/pull)
              Analytics (fare, surge zones)
```

**Talking points:**
1. **Location is hot, ride state is truth.** Driver GPS pings every few seconds → Redis GEO (sorted set by geohash) or a grid in memory; ride lifecycle → transactional DB.
2. **Matching is a bursty, short-lived computation** — stateless service, reads location store, writes ride state. No locks needed *in the service* if the DB row CAS (WHERE status=AVAILABLE) is the atomicity anchor.
3. **Everything rides on events after match:** ride.completed → fare compute → receipt → notification. Decouples the matching path from slow consumers.
4. **No double-assignment at scale:** the atomic claim is the driver-state row update (conditional UPDATE), same guarantee as the in-memory per-driver lock.
5. **Idempotency:** retrying RequestRide after a timeout must not create two rides — client request ID.
6. **Driver location writes and booking reads scale separately** — that's *why* they're separate stores.

---

## What to actually WRITE in the round (40 lines, not 300)

If time is short, write exactly these:
1. `Driver` struct + status enum
2. `Ride` struct + `transition()` with valid-transitions map
3. `assign()` — the check-and-set under driver lock
4. `findNearby(pickup, radius)` — the scan version + one line "geohash/quadtree at scale"
5. `CompleteRide` fare computation

Everything else: boxes on the board, one-line signatures.

---

## 1-YOE self-check

- [ ] Asked "on-demand Uber-style or reservation-style?" before designing
- [ ] Drew the ride state machine and enforced valid transitions
- [ ] Driver double-assignment guarded by check-and-set (lock or DB CAS)
- [ ] Geo search: naive scan stated as baseline, geohash/quadtree named for scale
- [ ] Location updates decoupled from booking path
- [ ] Fare behind a strategy; surge as multiplier
- [ ] HLD: location store vs ride store separated, events after completion
- [ ] Idempotency mentioned unprompted
