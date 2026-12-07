# Entity Identification

## The 3-Step Filter

```
1. Extract nouns from requirements
2. Apply the Core Operation Test — does this noun participate in the main 2–3 operations?
   YES → keep. NO → discard or inline as a field.
3. Classify what kind of thing it is:
   - Has identity + state + behaviour     → Core Entity (struct with methods + mutex)
   - Immutable data bundle                → Value Object (struct, no mutex)
   - Behaviour varies by implementation   → Strategy Interface
   - Discrete fixed values                → Enum/const
   - Single value                         → Inline as a field
```

---

## Entity Count by Problem Size

| Problem | Target Entities |
|---|---|
| Simple (Tic-Tac-Toe, Vending Machine) | 2–4 |
| Medium (Parking Lot, Pub-Sub) | 4–7 |
| Complex (Chess, Uber) | 6–10 |

More than this = over-engineered.

---

## What Always Gets Cut

These are never entities unless the problem statement explicitly names them:

`User` `Admin` `PaymentGateway` `Address` `AuditLog` `ParkingHistory`

If you find yourself modelling a User when the problem is a parking lot, stop.

---

## Core Entity vs Value Object

| Trait | Core Entity | Value Object |
|---|---|---|
| Has a mutex | Yes | No |
| Has mutable state | Yes | No |
| Returned by reference | Yes `*Slot` | Usually by value `Ticket` |
| Has its own methods | Yes | Minimal |

---

## Relationships — Keep It Simple

```
ParkingLot --has-many--> Floor       (composition — Lot owns Floors)
Floor      --has-many--> Slot        (composition — Floor owns Slots)
ParkingLot --uses------> PricingStrategy  (association — strategy interface)
Ticket     --references-> Vehicle    (dependency — Ticket holds Vehicle data)
```

Avoid bidirectional relationships — they create circular dependencies in Go.

---

## When to Create a Strategy Interface

When the same operation needs different implementations:
- Pricing: hourly vs flat vs tiered
- Allocation: first-available vs nearest-entrance
- Message delivery: sync vs async

One interface, defined before any implementation. That's enough to show extensibility thinking.
