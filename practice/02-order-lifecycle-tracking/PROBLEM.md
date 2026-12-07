# Problem 2: Order Lifecycle & Tracking

Design the order management + tracking system for a food delivery app.

## Functional Requirements
- An order moves through statuses: PLACED → CONFIRMED (restaurant accepts) → PREPARING → OUT_FOR_DELIVERY (rider picked up) → DELIVERED
- An order can be CANCELLED from PLACED or CONFIRMED only (once cooking starts, no cancellation)
- Users can view the current status and full status history of their order (with timestamps)
- Restaurants confirm or reject a placed order
- Riders mark orders picked up and delivered
- Invalid transitions must be rejected (e.g. delivering an order that was never confirmed)

## Also state
- In-memory storage, then sketch the DB schema
- 25 min pace
