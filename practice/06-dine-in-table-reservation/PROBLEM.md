# Problem 6: Dine-In Table Reservation

Design a table reservation system for restaurants (Swiggy Dineout style).

## Functional Requirements
- Restaurants register tables with capacity (2, 4, 6 seats) and opening hours in time slots
- Users search available slots for a restaurant by date + party size and book one
- A booking holds the table for that time slot; the same table cannot be double-booked for overlapping slots
- Users can cancel; a cancelled slot becomes bookable again
- If the party size doesn't match any table exactly, seat them at the smallest table that fits (a 2-top party can take a 4-seat table, blocking it)
- Two users attempting to book the same table slot concurrently — exactly one succeeds

## Also state
- In-memory storage, then sketch the DB schema
- 25 min pace
