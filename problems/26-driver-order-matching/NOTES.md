# Driver-Order Matching with Constraints — LLD Notes (1 YOE)

## Requirements
- Assign drivers to orders under matching rules
- Orders: VIP / Non-VIP
- Drivers: rating (e.g. 1.0–5.0)
- Matching conditions vary by order type and driver attributes

## Assumptions (state in round)
- One active order per driver; one driver per order
- In-memory, single instance
- Matching is synchronous at order creation
- VIP rules first, Non-VIP fills remaining drivers

## Matching rules (concrete, fix them early with the interviewer)
- VIP order → driver rating >= 4.5 only
- Non-VIP order → any available driver
- Both → nearest driver among eligible, with rating as tiebreak
- No eligible driver → order stays PENDING, retried when drivers free up

## Entities
- Order { ID, IsVIP, Pickup, Drop, Status (PENDING/ASSIGNED/COMPLETED/CANCELLED), DriverID }
- Driver { ID, Rating, Status (OFFLINE/AVAILABLE/ON_ORDER), Location }
- MatchRule (interface) — eligibility predicate: CanMatch(driver, order) bool
- MatchStrategy (interface) — ranking: pick best among eligible
- MatchingService { drivers, orders, mu }

## Design decisions
- Rules as predicates (CanMatch) vs one big if-chain:
  - new rule = new struct, service unchanged — open/closed
  - e.g. VIPRatingRule, MinRatingRule, DistanceRule — composable with AND
- Strategy for ranking (nearest-first vs rating-first) — swappable per order type
- Eligibility check and claim must be atomic (same lesson as cab booking):
  check-and-set driver status under per-driver lock
- PENDING orders retried when a driver frees up (completion event → re-match)
- Distance: haversine or grid euclidean — say the simplification

## Concurrency
- Per-driver mutex for the claim (AVAILABLE → ON_ORDER)
- Service RWMutex guards the driver/order maps only
- Re-match on completion runs under the same claim discipline

## Public API
- PlaceOrder(order) → assigned driver or PENDING
- CompleteOrder(orderID) → frees driver, tries PENDING orders
- RegisterDriver(rating, location) / SetOnline / SetOffline
- UpdateDriverLocation(id, loc)

## Extensibility answers
- New constraint (vehicle type, capacity) → new MatchRule, composable
- Priority among pending orders → priority queue instead of FIFO
- Driver bidding / batch matching → new MatchStrategy impl
- At scale: matching service stateless, driver state row-CAS claim, geo index (Redis GEO)

## Patterns
- Strategy (rules + ranking), Specification-lite (composable predicates)
- State machine on Order and Driver status

## Rejected
- One god-function with nested ifs — every new rule edits the hot path
- Global lock across matching — serializes the whole city
- Matching on PENDING orders by polling — event-driven re-match on completion
