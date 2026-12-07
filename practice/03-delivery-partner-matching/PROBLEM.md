# Problem 3: Delivery Partner Matching

Design the system that assigns delivery partners to ready orders.

## Functional Requirements
- Delivery partners go online/offline and have a rating and current location
- Orders become READY at a restaurant and need a rider assigned
- A partner is matched by proximity to the restaurant; partners with rating below 4.0 are not assigned high-priority (surge/markup) orders
- If no eligible partner, the order goes to a pending pool and is retried when any partner frees up or comes online
- A partner can have at most one active order at a time
- Two concurrent orders must never be assigned the same partner

## Also state
- In-memory storage; mention the HLD answer for scale
- 25 min pace
