# Problem 1: Food Ordering — Cart & Checkout

Design the cart and checkout flow for a food delivery app like Swiggy.

## Functional Requirements
- Users can add and remove items to/from their cart; adding an existing item increases quantity
- Each user has exactly one active cart
- Users can apply a discount at checkout (percent off, flat off, and the restaurant may run "buy 2 get 1" offers)
- On checkout, payment is taken via a payment method (UPI, card, wallet); on success the cart becomes an order and is emptied
- If payment fails, the user must not lose their cart

## Also state
- In-memory storage, then sketch the DB schema
- 25 min pace
