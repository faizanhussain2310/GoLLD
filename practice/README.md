# Swiggy LLD+HLD Round (1 hr) — Cart Example

## What the round actually is

40–45 min LLD + 10–15 min HLD, one problem, one prompt. You talk, they type code or you type code. The panel grades: entities + relationships, patterns (named, not implied), DB schema, and whether you can defend trade-offs.

## Do you need UML / class diagrams?

**No.** Nobody asks you to draw boxes with arrows in a coding round. You need the *vocabulary* (composition vs aggregation) for ONE line per relationship — "Cart has-many CartItems, and CartItem just references Product" — that's it. Skip diagrams entirely, form the structs and speak the relationships out loud. If they ask for a diagram, they mean "show me your entities on the screen" — your typed structs ARE the diagram.

## The script — cart problem, minute by minute

### Min 0–5: Clarify (3–5 questions, out loud)

- "Multi-user service, one active cart per user?"
- "Prices from a product catalog, single price per product — no variants?"
- "Discounts — a fixed set of types applied at checkout, or pluggable?"
- "In-memory for the round, and I'll sketch the DB schema after?"
- "Payment gateway — assume it succeeds/fails and I handle the failure path?"

Why: interviewers score requirement gathering. Skipping this = starting at a lower tier before you've typed anything.

### Min 5–10: Verbal design — verbs first

"The core operations are AddItem, RemoveItem, Checkout, and Pay. That gives me Product, CartItem, Cart, Order, Receipt — and two pluggable things, discount and payment, which I'll make interfaces."

Why: verbs → nouns is faster and produces fewer junk entities than brainstorming nouns. State it in under a minute, then start typing.

### Min 10–20: Type entities + name relationships (while typing, one line each)

```go
type Product struct {
    ID         string
    Name       string
    PriceCents int64 // money is always int64 cents, never float
}

type CartItem struct {
    Product Product
    Qty     int
}

func (ci CartItem) LineTotal() int64 { return ci.Product.PriceCents * int64(ci.Qty) }

type Cart struct {
    mu     sync.Mutex // one lock per cart — carts never contend with each other
    UserID string
    items  map[string]*CartItem // productID -> line; add bumps qty, O(1)
}
```

Say while typing:
- "Cart has-many CartItems — the cart owns its lines; delete the cart, lines die."
- "CartItem references Product — association, not ownership; the product exists without any cart."
- "map keyed by productID — adding an existing item bumps qty, no duplicate lines."

### Min 20–35: Core ops + checkout

```go
func (c *Cart) AddItem(p Product, qty int) error // qty>0; existing -> qty += qty
func (c *Cart) RemoveItem(productID string) error
func (c *Cart) Subtotal() int64

type Discount interface {
    Apply(subtotal int64) int64 // returns amount to subtract
}

type PercentOff struct{ Pct int }
type FlatOff struct{ AmountCents int64 }

type PaymentMethod interface{ Pay(amountCents int64) error }

func Checkout(cart *Cart, ds []Discount, pay PaymentMethod) (*Receipt, error) {
    sub := cart.Subtotal()
    for _, d := range ds { // fixed order — say the order matters, rules engine is overkill
        amt := d.Apply(sub)
        if amt > sub { amt = sub }
        sub -= amt
    }
    if err := pay.Pay(sub); err != nil {
        return nil, err // CART SURVIVES — never clear before payment confirms
    }
    cart.Clear()
    return receipt, nil
}
```

Say while typing:
- "Strategy pattern twice — discount and payment. New type plugs in, checkout unchanged. That's Open/Closed."
- "Discount order matters — percent before flat vs after gives different totals. I fix the order explicitly rather than build a rules engine."
- "Payment fails → cart survives. Clearing before confirmation loses the sale."
- "Cart lock is NOT held during Pay() — payment is I/O, never under a lock."

### Min 35–45: Schema + extensibility (if asked, or offer it)

```sql
products    (id, name, price_cents)
carts       (id, user_id UNIQUE, status)
cart_items  (cart_id, product_id, qty, PK(cart_id, product_id))
orders      (id, user_id, total_cents, status)
order_items (order_id, product_id, qty, unit_price_cents) -- snapshot price!
```

Say:
- "unit_price_cents snapshots the price into order_items — a later price change must never mutate a past order."

Extensions, name them, don't build: stock check on AddItem → coupon codes (a coupon is just a named discount, map lookup) → cart expiry reaper.

### Min 45–60: HLD (60–90 seconds, boxes with labeled arrows)

"Cart service reads/writes active carts in Redis — carts are ephemeral and read-heavy.
Checkout service writes orders to Postgres, creates order with status PENDING.
Payment is async: PENDING order + a hold with TTL; payment webhook confirms; a reaper cancels expired holds.
Kafka event order.confirmed → inventory and notification consumers. Idempotency key on checkout so a retry never double-orders."

That's the whole HLD answer. Arrow labels (which DB, which queue, which event) are what separate this from boxes-with-no-labels.

## The universal 10-point checklist (any problem)

1. 3–5 clarifying questions before typing
2. Verbs → nouns, stated out loud
3. Entities typed, each relationship named in one line
4. Money = int64 cents (never float — say it unprompted)
5. Every struct with a map gets a mutex; one lock per aggregate
6. Strategy pattern for anything pluggable — NAME it
7. State machines for anything with a lifecycle (order, ride, booking)
8. Never return internal maps — snapshot copies
9. DB schema: snapshot mutable data into line items
10. HLD: services + labeled stores/queues + idempotency + async payment with TTL hold

## Traps that sink the round

- Typing before asking anything
- float anywhere near money
- Clearing the cart (or committing anything) before payment confirms
- Holding a lock across I/O
- Singleton "because best practice" — only with a reason
- HLD boxes without labels
- No failure modes: payment fails, retry double-books, hold expires — mention one unprompted

## Swiggy-probable prompts (prep order)

1. Food ordering / cart + checkout (this doc) — their home turf, most likely
2. Order tracking / state machine (order lifecycle: placed → confirmed → prep → out for delivery → delivered)
3. Delivery partner matching (your driver-matching deciders: rules as predicates, claim check-and-set, rematch on completion)
4. Restaurant menu / inventory (menu versioning — snapshot the menu into the order, same lesson as price snapshot)
5. Generic fallback: rate limiter, splitwise, elevator — your problems/ folder covers these
