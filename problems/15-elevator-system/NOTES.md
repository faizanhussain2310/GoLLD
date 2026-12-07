Functional Requirements
- The elevator system should consist of multiple elevators serving multiple floors.
- Each elevator should have a capacity limit and should not exceed it.
- Users should be able to request an elevator from any floor and select a destination floor.
- The elevator system should efficiently handle user requests and optimize the movement of elevators to minimize waiting time.
- The system should prioritize requests based on the direction of travel and the proximity of the elevators to the requested floor.
- The elevators should be able to handle multiple requests concurrently and process them in an optimal order.
- The system should ensure thread safety and prevent race conditions when multiple threads interact with the elevators.


Phase 1 — Clarifying Questions
1. How many elevators and floors does the building have? (affects map sizing and dispatcher logic)
2. Is capacity measured by number of passengers or by weight? (changes how we track load)
3. Should an elevator stop to pick up a passenger mid-route if it is already carrying someone? (determines if requests are queued or immediately processed)
4. Do we need to simulate door open/close delays, or is travel time sufficient? (scopes the simulation)
5. Is this a single building? Can new elevators or floors be added at runtime?

Assumptions (things not asked, stated upfront):
- Single building, fixed number of floors at startup
- Capacity = max number of queued requests per elevator (not weight-based)
- Door open/close is instant; travel simulated with time.Sleep per floor
- No emergency stop or maintenance mode required
- No user identity tracking — requests are anonymous (sourceFloor, destinationFloor)


Phase 2 — Entities
- Direction          enum { UP, DOWN, IDLE }
- Request            (sourceFloor int, destinationFloor int)
- Elevator           (id, capacity, currentFloor, direction, requests chan *Request, mu RWMutex)
- ElevatorStatus     (id, currentFloor, direction, capacity) // snapshot returned to callers — never expose internals
- ElevatorManager    (elevators map[int64]*Elevator, mu Mutex)
- ElevatorSystem     interface { AddElevator, MakeRequest, GetElevatorStatus }
- elevatorSystemImpl (manager *ElevatorManager) // concrete type behind the interface

Removed from original design:
- ElevatorState struct    → folded into Elevator fields (direction + currentFloor)
- upStops/downStops       → replaced by requests channel (Go-idiomatic queue)
- FloorManager / Floor    → floors are plain ints, no domain logic needed
- User                    → YAGNI, not in requirements


Phase 3 — Relationships
- ElevatorSystem owns ElevatorManager (single coordinator)
- ElevatorManager owns a map of Elevators; assigns requests via nearest-elevator dispatch
- Each Elevator owns a buffered requests channel; one goroutine per elevator drains it
- Request flows: caller → ElevatorSystem.MakeRequest → ElevatorManager.RequestElevator
                 → findBestElevator → Elevator.AddRequest → channel → run() goroutine
                 → processRequest → moveToFloor (pick up) → moveToFloor (drop off)


Phase 4 — Core Data Structures
- map[int64]*Elevator   for O(1) lookup by elevator ID
- chan *Request          buffered channel per elevator; capacity = max queued requests
  - producers: ElevatorManager.RequestElevator (holds m.mu, then sends)
  - consumer:  Elevator.run() goroutine (one per elevator, blocks on channel)
- Dispatcher algorithm: nearest elevator — min abs(currentFloor - sourceFloor)
  - simple, correct, explainable in 30 seconds
  - upgrade path if asked: SCAN (upStops/downStops sorted slices)

Locking model:
- ElevatorManager.mu (sync.Mutex)   — protects the elevators map
- Elevator.mu (sync.RWMutex)        — protects currentFloor and direction
- Rule: release ElevatorManager.mu before calling Elevator.GetStatus (no nested locks)


Phase 5 — Public API (interface methods only)
- AddElevator(capacity int) int64
    creates elevator, starts its goroutine, returns its ID

- MakeRequest(sourceFloor, destinationFloor int) error
    finds nearest elevator, enqueues Request on its channel
    errors: ErrNoElevatorsAvailable, ErrElevatorQueueFull

- GetElevatorStatus(id int64) (ElevatorStatus, error)
    returns a snapshot (copy) of elevator state — never returns internal pointers
    errors: ErrElevatorNotFound


Phase 6 — Key Decisions & Trade-offs
- Channel as queue vs sorted slice:
    Channel is simpler and Go-idiomatic. Sorted upStops/downStops give true SCAN
    but add 40+ lines and are hard to explain under pressure. Use channel for interview,
    mention SCAN as the production upgrade.

- Nearest elevator vs SCAN:
    Nearest is O(n) scan of all elevators, sufficient for interview scale.
    SCAN would reduce average wait time in high-traffic scenarios.

- One goroutine per elevator:
    Each elevator's run() goroutine serialises its own requests — no mutex needed
    inside processRequest itself. The RWMutex only guards the fields read by
    the dispatcher (currentFloor, direction).
