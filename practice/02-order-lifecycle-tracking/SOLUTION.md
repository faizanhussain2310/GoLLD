Carifications: 

- Assuming the cart will already be present in the system when the order is placed 
- We will be maintaining a table having the audits logs when the order status changes, so that we can track the order history with timestamps.


Entities: 

- Cart (ID, userId, cartItems, map[cartItemID]Quantity)
- CartItem (ID, Name, Price)
- Order (ID, userId, cartId, status, createdAt, totalAmount)
- OrderStatusHistory (ID, OrderID, CurrentStatus, ChangedFromStatus, UpdatedAt)
- OrderStatus [ENUM] (PLACED, CONFIRMED, PREPARING, OUT_FOR_DELIVERY, DELIVERED, CANCELLED)


Public APIs: 

- AddToCart (userId, CartItem, Quantity)
- PlaceOrder (userId, cartID) -> (*Receipt, error)
- ViewOrderStatusHistory (userId, orderId) -> ([]OrderStatusHistory, error)
- UpdateOrderStatus (orderId, newStatus) -> error (Called by restaurant/rider to update the order status)
- CancelOrder (orderId) -> error (Called by user/restaurant to cancel the order if the order is in PLACED or CONFIRMED status)


State Machine For Order Status Transitions: 

```go
var TransitionState = map[OrderStatus][]OrderStatus{
  PLACED:          {CONFIRMED, CANCELLED},
  CONFIRMED:       {PREPARING, CANCELLED},
  PREPARING:       {OUT_FOR_DELIVERY},
  OUT_FOR_DELIVERY: {DELIVERED},
  DELIVERED:       {},
  CANCELLED:       {},
}
```


Core Funtionalities: 

- PlaceOrder:
```go
func (sys *System) PlaceOrder(userId, cartId) (*Receipt, error) {
	// go to cart service
	cart := sys.cartService.GetCart(cartId)
	if cart == nil {
    return nil, errors.New("cart not found")
	}

	// create Order
	// be mindful that we will calculate the total amount from the cart items and their quantities by taking the lock on the cart
  cart.mu.Lock()
  totalAmount := cart.Subtotal()
  cart.mu.Unlock()

	order := &Order{
    ID:        generateOrderID(),
    UserID:    userId,
    CartID:    cartId,
    Status:    PAYMENT_PENDING,
    CreatedAt: time.Now(),
    TotalAmount: totalAmount,
  }
  //push the audit log to the order status history table with the initial status as PAYMENT_PENDING

  // Payemnt Gateway Integration
  err := sys.paymentGateway.Pay(order.TotalAmount)
  if err != nil {
    return nil, err
  }

  // Save Order to DB
  order.Status = PLACED
  //push the audit log to the order status history table with the initial status as PLACED
  sys.orderRepository.Save(order)

  return &Receipt{OrderID: order.ID, TotalAmount: order.TotalAmount}, nil
}

func (sys *System) UpdateOrderStatus(orderId string, newStatus OrderStatus) error {
  order := sys.orderRepository.Get(orderId)
  if order == nil {
    return errors.New("order not found")
  }

  // Check if the transition is valid
  validTransitions := TransitionState[order.Status]
  isValid := false
  for _, status := range validTransitions {
    if status == newStatus {
      isValid = true
      break
    }
  }
  if !isValid {
    return errors.New("invalid status transition")
  }

  // Update the order status
  order.mu.Lock()
  defer order.mu.Unlock()
  oldStatus := order.Status
  order.Status = newStatus
  // //push the audit log to the order status history table with the initial status as newStatus
  sys.orderRepository.Update(order)

  // Log the status change in OrderStatusHistory
  history := &OrderStatusHistory{
    OrderID:          order.ID,
    CurrentStatus:    newStatus,
    ChangedFromStatus: oldStatus,
    UpdatedAt:        time.Now(),
  }
  sys.orderStatusHistoryRepository.Save(history)

  return nil
}

func (sys *System) CancelOrder(orderId string) error {
  order := sys.orderRepository.Get(orderId)
  if order == nil {
    return errors.New("order not found")
  }

  // Check if the order can be cancelled
  validTransitions := TransitionState[order.Status]
  isValid := false
  for _, status := range validTransitions {
    if status == CANCELLED {
      isValid = true
      break
    }
  }

  // Update the order status to CANCELLED
  return sys.UpdateOrderStatus(orderId, CANCELLED)
}
```


DB Schema: 

```sql
cart (id, user_id, status) {Unique constraint on user_id where status = ACTIVE}
cart_items (cart_id, product_id, quantity) {PK(cart_id, product_id)}
order (id, user_id, status, created_at, total_amount)
order_items (order_id, product_id, quantity, unit_price) -- snapshot price!
order_status_history (id, order_id, current_status, changed_from_status, updated_at)
```
