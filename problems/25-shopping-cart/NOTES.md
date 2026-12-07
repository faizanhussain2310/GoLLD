# Shopping Cart — LLD Notes (1 YOE)

Round: add item, payment, discounts in different ways, then add extras in remaining time.

## Requirements
- Add/remove/update items; quantity per product
- Checkout with payment
- Multiple discount types, composable
- Thread-safe (concurrent adds from one user session)

## Assumptions (state in round)
- In-memory, one cart per user
- Single price per product (no variants)
- Discount order fixed by caller at checkout

## Entities
- Product { ID, Name, PriceCents }
- CartItem { Product, Qty } — one line per product; LineTotal()
- Cart { mu, userID, items map[productID]*CartItem }
- Discount (interface) / PaymentMethod (interface)
- Receipt { SubtotalCents, DiscountLines, TotalCents }
- CouponRegistry { map[code]Discount }

## Design decisions
- map[productID]*CartItem → O(1) add-bumps-qty, no duplicate lines
- Money = int64 cents, never float (0.1+0.2 != 0.3)
- One mutex per cart → carts don't contend with each other
- Snapshot() returns copies — never expose the internal map
- Discounts: strategy pattern. PercentOff, FlatOff, BuyXGetY
  - BuyXGetY needs cart contents → Apply(cart, subtotal) — seam acknowledged early
  - Complete groups only: qty / (X+Y) * Y free units
- Discount floors at zero; running subtotal shrinks per discount (order matters — say it)
- Coupon = named discount (map lookup), nothing more
- Payment = strategy again (UPI/Card/Wallet)
- Cart survives failed payment; cleared only after Pay() succeeds

## Concurrency
- Cart.mu guards all mutations; Subtotal/Snapshot take the same lock
- Checkout takes cart lock via Subtotal/Snapshot/clear — no lock held during Pay()
  (payment I/O never under the cart lock)

## Public API
- AddItem(p, qty) / RemoveItem(id) / UpdateQty(id, qty)
- Subtotal() / Snapshot() / IsEmpty()
- Checkout(cart, []Discount, PaymentMethod) (*Receipt, error)
- CouponRegistry.Register / Lookup

## Extensibility answers
- New discount type → implement the interface, zero checkout changes
- Coupons/expiry → reaper goroutine or timestamp check
- Stock → Product.Stock + check in AddItem
- Receipt breakdown already itemized (DiscountLines)

## Patterns
- Strategy ×2 (Discount, PaymentMethod) — say the reuse out loud
- No rules engine for 3 discount types — YAGNI

## Rejected alternatives
- float money — corrupts totals
- slice of items with linear scan — O(n) add, duplicate lines
- clearing cart before payment — lost sale on payment failure
- singleton cart manager — unnecessary; carts are independent
