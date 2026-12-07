# Train Ticket Booking System — LLD Round Plan (1 YOE)

**Interview flow (60 min):** 5 min requirements → 10 min entities/relationships → 20 min core logic (seat allocation + concurrency) → 10 min waitlist → 10 min HLD → 5 min ext/bonus.

---

## Phase 1 — Requirements (state your assumptions out loud)

**Functional:**
- Users search trains between source/destination on a date
- Users book seats on a train; system assigns a seat
- Users can cancel; cancelled seats become available
- Waitlist when train is full; auto-promote on cancellation
- Multiple coach types per train (SL, 3A, 2A, 1A) — each has its own inventory

**Non-functional (say these — 1 YOE candidates rarely do):**
- No double-booking of the same seat on the same date (correctness > speed)
- Booking must be atomic: payment + seat hold + confirmation
- Read-heavy: search >> bookings (say 100:1)

**Explicitly out of scope (call out):** payments gateway integration, refunds, partial waitlist, tatkal quotas, food ordering.

---

## Phase 2 — Entities (whiteboard this)

```
User        { id, name, email }
Train       { number, name, route []Station, coaches map[coachID]*Coach }
Station     { code, name }
Route stop  { stationCode, arrival, departure, dayOffset }
Coach       { id, type (SL/3A/2A/1A), seats []*Seat }
Seat        { number, coachID, bookings []SeatBooking }  // per-date occupancy
Booking     { id, userID, trainNumber, date, coachID, seatNumber,
              status (WAITLISTED/CONFIRMED/CANCELLED), waitlistPos }
SeatBooking { date, bookingID }   // reservation record on a seat
```

**Key insight to state:** a Train is a *template* (runs daily); the (train, date) pair is the actual inventory. So occupancy is keyed by **seat + date**, not seat alone. This is the #1 modeling mistake interviewers bait you into.

**Segment booking (advanced, mention only if asked):** a seat can be held by different passengers on different *segments* of the route (you board at A, I board at C). If interviewer doesn't ask, say "assuming full-route booking for simplicity — segment logic extends SeatBooking with from/to stop indexes."

---

## Phase 3 — Core logic: seat allocation

```
func (t *Train) FindFreeSeat(date, coachType) (*Seat, error):
    for each coach of type:
        for each seat:
            if seat is free on date → return seat
    return nil, ErrNoSeats

func Book(user, train, date, coachType):
    seat = FindFreeSeat(...)         // 1. find
    if seat == nil → join waitlist   // 2. fallback
    seat.Hold(date, bookingID)       // 3. occupy
    create Booking{status: CONFIRMED}
```

**Say the trap out loud:** find → hold is two steps; two concurrent bookings can both "find" the same seat. That's the concurrency section below.

---

## Phase 4 — Concurrency (the make-or-break section)

**Rule: one lock per (train, date) inventory — not global, not per-seat.**

- **Global lock:** all trains serialize — search/book contention collapses throughput. Wrong.
- **Per-seat locks:** need lock ordering to avoid deadlock when a booking spans seats; complexity buys nothing. Wrong.
- **Per train+date:** bookings for Rajdhani-12345 on 22nd don't contend with bookings for the 23rd or other trains. Right granularity.

```go
type Inventory struct {
    mu    sync.Mutex
    seats map[seatKey]*SeatStatus   // seatKey = coachID + seatNo
    date  time.Time
}

func (inv *Inventory) Book() (seatKey, error) {
    inv.mu.Lock()
    defer inv.mu.Unlock()
    // find free seat + mark occupied + append waitlist logic — atomic
}
```

**If they push further (senior-grade answer):**
- Optimistic locking: `UPDATE ... WHERE version = v` or `WHERE status='FREE'` — one DB row owns the truth, no app-level lock
- Redis/DB transaction: `SELECT ... FOR UPDATE` inside a transaction — same effect, persistence-aware
- Seat-hold with TTL: booking holds a seat for 10 min pending payment; a reaper releases expired holds

---

## Phase 5 — Waitlist

```
Waitlist { mu sync.Mutex, q []*Booking }   // FIFO per coachType

On booking failure:
    booking.status = WAITLISTED; append to q

On cancel:
    seat freed → pop head of q for that coachType
    → if seat still free for that date: confirm head booking, notify
```

State: "waitlist promotion is just a booking that reuses the cancel path — same lock, same atomic section, no special cases."

---

## Phase 6 — Search (keep it minimal)

- `SearchTrains(from, to, date)` → filter trains whose route contains from before to
- Availability = total seats − booked for (train, date, coachType)
- Cache availability counts if probed (read-heavy); invalidate on book/cancel

---

## Phase 7 — Public API surface (write these signatures on the board)

```go
SearchTrains(from, to string, date time.Time) []TrainResult
BookTicket(userID, trainNo int, date, coachType) (*Booking, error)
CancelTicket(bookingID) error
GetBookingStatus(bookingID) (*Booking, error)
```

---

## HLD (last 10 min)

```
Client (Web/App)
   │
API Gateway ──► Auth svc
   │
Search Service ──► Train Catalog DB (trains, routes) + Redis cache
   │
Booking Service ──► Booking DB (bookings, seat inventory)
   │                  └─ seat inventory locked per (train,date): row locks / Redis
   │
Payment Service ──► Payment Gateway (async confirmation via queue)
   │
Notification Service ◄── Kafka: booking.confirmed / waitlist.promoted events
```

**Talking points:**
1. **CQRS-lite:** search hits catalog + cache (read-optimized); booking hits the transactional store. Different DBs, different scaling.
2. **Inventory = hot state:** seat availability for a popular train on a popular date is a contention point. One Redis key per (train, date, coachType) with atomic DECR, or DB row locks — say "correctness first, a slightly overbooked-by-race train is a business incident."
3. **Payment is async:** booking creates a PENDING booking + seat hold (TTL 10 min); payment webhook confirms; a reaper job cancels expired holds. Never block the user on the gateway.
4. **Waitlist promotion is event-driven:** cancel → event → promoter consumes → confirms next in queue → notification. Decouples cancellation from promotion logic.
5. **Idempotency:** booking API takes a client-generated request ID; retries (network flake, double-tap) must not create two bookings.
6. **Scale numbers to drop:** IRCTC-scale: thousands of trains, lakhs of seats, booking spikes at 8AM/10AM tatkal opens. Availability counts are cacheable; the actual seat assignment is not.

---

## Rejection post-mortem guesses (since the candidate "thought it went well")

The common silent killers in this exact round:
1. **Seat model missed the date dimension** — seat booked per (seat, date), not per seat. If your Seat had a `booked bool`, that's likely the reject.
2. **Concurrency answer was hand-wavy** — "we'll use a lock" without saying *which* lock, *what granularity*, and *why not per-seat*. Interviewers grade granularity reasoning specifically.
3. **Book/cancel not atomic with waitlist promotion** — cancel frees a seat but forgot to promote waitlist head.
4. **No failure modes:** payment fails after seat assigned, duplicate booking on retry, hold expiry. If never mentioned, looks like you've never shipped anything.
5. **HLD was boxes without data flow** — arrows must carry labels (which DB, which queue, what event).

---

## What "1 YOE correct" looks like (self-check)

- [ ] Said assumptions out loud in first 5 min
- [ ] Train is template, (train, date) is inventory — said explicitly
- [ ] Seat occupancy keyed by date
- [ ] Lock granularity reasoned (per train+date), rejected global & per-seat with reasons
- [ ] Cancel promotes waitlist inside the same critical section
- [ ] Payment async with hold + TTL + reaper
- [ ] Idempotency mentioned unprompted
- [ ] HLD arrows labeled with data stores and events
