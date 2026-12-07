# Problem 7: Split Bill & Group Payments

Design a bill-splitting feature for group food orders (Splitwise-style, adapted to a food app).

## Functional Requirements
- A group order has a total and multiple participants
- The bill can be split by equal shares, exact amounts, or by item (each participant claims items they ate)
- A participant can pay their share; the share is marked PAID
- Anyone can settle another participant's share on their behalf
- The order shows per-participant balance and overall settlement status (PARTIALLY_PAID, SETTLED)
- Equal + exact splits must always sum to the order total in cents — no rounding leakage, no negative shares
- Concurrent payments on the same bill must never corrupt the collected total

## Also state
- In-memory storage, then sketch the DB schema
- 25 min pace
