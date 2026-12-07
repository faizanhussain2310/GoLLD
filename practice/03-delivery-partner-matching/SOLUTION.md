Clarifications: 

- Assuming for every order, there will be a boolean flag indicating whether it is a high-priority order or not. This will help in filtering out partners with ratings below 4.0 for high-priority orders.
- We will be implementing a strategy pattern for the matching algorithm, allowing us to easily swap out different matching strategies in the future if needed.
- Assuming cart will be created before the order is created, and the cart will contain all the items that the user wants to order. The cart will be passed to the CreateOrder API along with other details.


Entities: 

- Rider (ID, Name, VehicleType, VehicleNumber, DrivingLicence, Rating, Status, Location) {Status can be DELIVERY_ASSIGNED, IDLE, OFFLINE}
- Location (Latitude, Longitude)
- Restaurant (ID, Name, Location)
- Order (ID, UserID, CartID, Status, RestaurantID, DeliveryLocation, IsHighPriority) {Status can be READY, ASSIGNED, DELIVERED}


Public APIs: 
- RegisterRider(name, vehicleType, vehicleNumber, drivingLicence, rating, location) error
- UpdateRiderStatus(riderID, status) error
- UpdateRiderLocation(riderID, location) error
- RegisterRestaurant(name, location) error
- CreateOrder(userID, cartID, restaurantID, deliveryLocation, isHighPriority) error
- AssignRiderToOrder(orderID) error


Transition State Diagram For Riders: 

```go
var TransitionMap = map[RiderState][]RiderState{
  OFFLINE:        {IDLE},
  IDLE:           {DELIVERY_ASSIGNED, OFFLINE},
  DELIVERY_ASSIGNED: {IDLE},
}
```


Core Functionalities: 

- Update Rider Location
```go
func (sys *DeliverySystem) UpdateRiderLocation(riderID string, latitude float64, longitude float64) error {
  rider, exists := sys.riders[riderID]
  if !exists {
    return fmt.Errorf("Rider not found")
  }
  rider.mu.Lock()
  rider.Location = Location{Latitude: latitude, Longitude: longitude}
  rider.mu.Unlock()
  return nil
}

func (sys *DeliverySystem) UpdateRiderStatus(riderID string, status RiderState) error {
  rider, exists := sys.riders[riderID]
  if !exists {
    return fmt.Errorf("Rider not found")
  }
  rider.mu.Lock()
  defer rider.mu.Unlock()
  // Check if the transition is valid
  validTransitions := TransitionMap[rider.Status]
  isValid := false
  for _, validStatus := range validTransitions {
    if validStatus == status {
      isValid = true
      break
    }
  }
  if !isValid {
    return fmt.Errorf("Invalid status transition from %v to %v", rider.Status, status)
  }
  rider.Status = status
  return nil
}

func (sys *DeliverySyster) AssignRiderToOrder(orderID string) error {
	// Get the snapshot of all the riders in our DeliverySystem
	RiderManager.mu.RLock()
	Riders := make([]*Rider, 0, len(RiderManager.riders))
  for _, rider := range RiderManager.riders {
    Riders = append(Riders, rider)
  }
  RiderManager.mu.RUnlock()

  // Traverse through the list of riders and find the eligible rider based on the order's priority and proximity
  // By Default, search the restaurants location having a radius of 5km, if no rider found, increase the radius to 10km and then 15km
  for _, rider := range Riders {
    if rider.Status == IDLE && (order.IsHighPriority && rider.Rating >= 4.0 || !order.IsHighPriority) {
      distance := calculateDistance(rider.Location, order.Restaurant.Location)
      if distance <= 5.0 { // Assuming distance is in kilometers
        // Assign the rider to the order
        rider.mu.Lock()
        rider.Status = DELIVERY_ASSIGNED
        order.Status = ASSIGNED
        order.AssignedRiderID = rider.ID
        rider.mu.Unlock()
        return nil
      }
    }
  }

  // Add The order to the pending pool if no eligible rider is found
  sys.pendingOrders = append(sys.pendingOrders, order)
  return fmt.Errorf("No eligible rider found for order %v, added to pending pool", order.ID)
}

// Background Job every 30 seconds to retry pending orders
func (sys *DeliverySystem) RetryPendingOrders() {
  sys.mu.Lock()
  defer sys.mu.Unlock()

  for i := 0; i < len(sys.pendingOrders); {
    order := sys.pendingOrders[i]
    err := sys.AssignRiderToOrder(order.ID)
    if err == nil {
      // Successfully assigned a rider, remove the order from the pending pool
      sys.pendingOrders = append(sys.pendingOrders[:i], sys.pendingOrders[i+1:]...)
    } else {
      // Move to the next order in the pending pool
      i++
    }
  }
}

```