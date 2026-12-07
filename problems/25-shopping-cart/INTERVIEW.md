# Shopping Cart — Online LLD Round (1 YOE)

Round shape: add item, pay, discounts in different ways, then add whatever fits the time.

## 0–5 min: ASK
1. "Single-user session cart or multi-user service?" → in-memory, one cart per user
2. "One quantity per item or multiples? Item variants (size/color)?"

Assume: items have a catalog price, cart holds quantity × item,
discounts applied at checkout in a defined order.

## 5–15 min: TYPE entities
```go
type Product struct { ID string; Name string; PriceCents int64 }

// CartItem: same product twice = one line with qty, not two entries
type CartItem struct { Product Product; Qty int }
func (ci CartItem) LineTotal() int64 { return ci.Product.PriceCents * int64(ci.Qty) }

type Cart struct {
    mu     sync.Mutex          // one cart, one lock: carts don't contend with each other
    UserID string
    items  map[string]*CartItem // productID -> line
}
```
Say: "map keyed by productID — adding an existing item bumps qty, O(1)."

## 15–35 min: TYPE core ops
```go
func (c *Cart) AddItem(p Product, qty int) error      // qty>0; existing → qty += qty
func (c *Cart) RemoveItem(productID string) error
func (c *Cart) UpdateQty(productID string, qty int) error // qty 0 = remove
func (c *Cart) Subtotal() int64
func (c *Cart) Snapshot() []CartItem                   // copy, never return the map
```
Money rule (say it unprompted): amounts are int64 cents, never float —
0.1+0.2 != 0.3 floats corrupt money.

## 35–50 min: TYPE discounts — STRATEGY PATTERN (the graded part)
```go
type Discount interface {
    Apply(subtotal int64) int64  // returns amount to subtract
}

type PercentOff struct{ Pct int }               // 10% off
type FlatOff   struct{ AmountCents int64 }      // ₹100 off
type BuyXGetY   struct{ ProductID string; X, Y int } // needs cart context →
                                                 // Apply(cart *Cart, subtotal int64) int64
```
Two answers that score:
1. Interface = new discount type plugs in, zero checkout changes
2. BuyXGetY needs cart contents, so the interface may take the cart —
   acknowledge the seam early instead of reworking later

Checkout composes them:
```go
func Checkout(cart *Cart, discounts []Discount) (Receipt, error) {
    sub := cart.Subtotal()
    for _, d := range discounts { sub -= d.Apply(sub) }
    if sub < 0 { sub = 0 }
    // then payment
}
```
Say: order matters (percent before flat vs after) — say "I fix the order
explicitly; a rules engine is overkill here."

## Payment — strategy again (2 min, reuse the point)
```go
type PaymentMethod interface{ Pay(amountCents int64) error }
// UPI, Card, Wallet — same pattern as discounts, name that out loud
```
Payment FAILS → cart must survive (no clearing before confirmation).

## Then add (pick by remaining time, in this order):
1. Cart-level validation: stock check, max qty
2. Empty-cart / payment-failure errors as sentinels
3. Receipt with itemized lines + discount breakdown
4. Cart expiry (reaper clears stale carts)
5. Coupon codes: map[code]Discount — a coupon is just a named discount

## Don't
- No float money, ever
- Don't return internal maps (snapshot)
- Don't clear the cart before payment confirms
- Don't build a discount "rules engine" for 3 discount types
