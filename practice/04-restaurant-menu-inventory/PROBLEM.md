# Problem 4: Restaurant Menu & Inventory

Design the menu and inventory system for restaurants on a food delivery platform.

## Functional Requirements
- A restaurant has a menu of items, each with name, price, and availability toggle
- Restaurants can add, update price, or mark items sold-out (but not delete — past orders reference items)
- Restaurants can toggle the entire restaurant open/closed
- Users browse a restaurant's menu and see only available items with current prices
- When a user orders, the order must snapshot the item names and prices at order time — later menu edits must never change a past order
- A menu item going sold-out while a cart contains it must be caught at checkout

## Also state
- In-memory storage, then sketch the DB schema
- 25 min pace
