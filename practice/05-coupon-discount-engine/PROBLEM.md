# Problem 5: Coupon & Discount Engine

Design the coupon/discount engine for a food delivery platform.

## Functional Requirements
- Coupons have a code, a discount type (percent off, flat off, free delivery), and constraints
- Constraints include: minimum order value, max discount cap (for percent coupons), expiry date, and usage limits (total uses and uses per user)
- Users can apply a coupon to their cart; the engine validates it and returns the discount amount or a specific rejection reason (expired, below min value, usage exhausted)
- Coupon usage count increments only on successful order placement, not on apply — applying the same coupon twice from two devices must not over-use it
- Restaurants/campaigns can create new coupon types without changing the engine

## Also state
- In-memory storage; concurrency is the core of this problem
- 25 min pace
