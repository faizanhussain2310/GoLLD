Functional Requirements
- The system should allow users to create and manage their trading accounts.
- Users should be able to buy and sell stocks, as well as view their portfolio and transaction history.
- The system should provide real-time stock quotes and market data to users.
- The system should handle order placement, execution, and settlement processes.
- The system should enforce various business rules and validations, such as checking account balances and stock availability.
- The system should handle concurrent user requests and ensure data consistency and integrity.
- The system should be scalable and able to handle a large number of users and transactions.
- The system should be secure and protect sensitive user information.


Phase 1
Clarifications
- Assuming market orders only for the core implementation (limit orders as an extension — needs fill condition + pending-order lifecycle).
- Assuming all-or-nothing fills (Order carries filledQty so partial fills are an extension).
- Assuming prices are mutable via an explicit UpdatePrice method; ticker goroutine only if asked.
- Assuming immediate settlement (T+0); T+1 would add a settlement queue + unsettled-holdings state.
- Assuming money is int64 paise/cents, never float64.
- Assuming the exchange is simulated — broker-side logic (locking, validation, atomic updates, rollback) is the core problem.


Phase 2
Entities:
- User (name, email, fundsAvailable, fundsLocked)
- UserManager (map[userId]*User)
- PortfolioManager (map[userId]map[symbol]int64)
- Order (symbol, userId, quantity, price, OrderType, Status)
- OrderManager (map[orderId]OrderExecutionType)
- Status (PENDING, EXECUTED, REJECTED, CANCELLED)
- Stock (symbol, name, price)
- StockManager (map[symbol]*Stock)
- OrderExecutionType [INTERFACE] (Market, Limit)
- OrderType (Buy, Sell)

Phase 3
Relationships:
- UserManager Manages Users
- PortfolioManager Manages Portfolios
- OrderManager Manages Orders
- StockManager Manages Stocks

Phase 4
Core Data Structures:
- Map for storing users, portfolios, orders, and order history.
- Mutex for synchronizing access to the data structures.

Phase 5
Public APIs:
- RegisterUser(name, email) int
- Deposit(accountId, amount) error
- Withdraw(accountId, amount) error
- AddStock(symbol, name, price) error
- UpdateStockPrice(symbol, newPrice) error
- GetStockQuote(symbol) (int64, error)
- PlaceOrder(accountId, symbol, qty, orderType) int
- GetPortfolio(accountId) []StockPurchased (deep copy)
- GetOrderHistory(accountId) []Order (copy)


Phase 6
Execution Flow (BuyOrder):
- Lock account → validate available balance >= qty × price → reserve funds → unlock.
- Lock portfolio → credit shares → unlock.
- Status = EXECUTED, append to order history.
- On failure at any step: rollback (release reservation / restore shares), status = REJECTED.

Execution Flow (SellOrder):
- Lock portfolio → validate holding >= qty → remove shares → unlock.
- Lock account → credit proceeds → unlock.
- Same rollback rule on failure.


Phase 7
Key Validations:
- qty > 0, price > 0, amount > 0.
- Buy: available balance >= qty × price (else InsufficientFundsException).
- Sell: portfolio holding >= qty (else InsufficientStockException).
- Double-sell prevention: sell orders lock/reserve shares, not just quantity check.


Phase 8
Test Recipe:
- Table-driven validation tests (happy + error paths, errors.Is on sentinel errors).
- Concurrent barrier test: N goroutines race to spend the same balance → assert exactly one succeeds / money conserved.
- Invariant: balance >= reserved >= 0; reservations = 0 after drain.
- Run: go test -race -count=5.


Phase 9
Design Decisions (details in DESIGN-DECISIONS.md):
- D1: Order as abstract class + BuyOrder/SellOrder (follows reference implementation).
- D2: Broker orchestrates validation atomically under per-account lock.
- D3: Per-account mutex over global mutex.
- D4: Market simulation: static/mutable/ticker levels.
- D5: Money as int64 paise.
- D6: Channels vs shared state — queue commands, share facts (prices).
- D7: Ticker + limit orders architecture — one ticker, one matcher, per-symbol order books.
