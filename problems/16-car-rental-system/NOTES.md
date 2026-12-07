Functional Requirements
- The car rental system should allow customers to browse and reserve available cars for specific dates.
- Each car should have details such as make, model, year, license plate number, and rental price per day.
- Customers should be able to search for cars based on various criteria, such as car type, price range, and availability.
- The system should handle reservations, including creating, modifying, and canceling reservations.
- The system should keep track of the availability of cars and update their status accordingly.
- The system should handle customer information, including name, contact details, and driver's license information.
- The system should handle payment processing for reservations.
- The system should be able to handle concurrent reservations and ensure data consistency.


Phase 1
Clarification:
- Since there is no mention of Driver's Details, we assume the system does not need to handle driver information apart from the Driver's License.
- Assuming Driver's license to be a unique identifier for the driver (which will be just a increasing integer).
- Assuming each car would have a per day rental price which they can modify at any time.
- Assuming if multiple cars are available, the system will assign the car with the lowest rental price per day.
- Assuming for payments, we would be having a payment gateway which will handle the payment processing.
- Assuming end date is exclusive (car returned on end date, available for new reservation same day).
- Assuming ModifyReservation only allows changing the date range, not the car.


Phase 2
Entities:
- Car(car id, model, year, license plate number, car type, rental price per day, driver id, reservations []DateRange)
- DateRange(start, end time.Time)
- CarType {ENUM (SEDAN, SUV, HATCHBACK)}
- Driver(driver id, driving license number)
- User(user id, name, contact details)
- Reservation(reservation id, cost, userId, carId, driverId, startDate, endDate)
- PaymentMethods {ENUM (CREDIT_CARD, DEBIT_CARD, UPI)}
- PaymentGateway {Interface}
- CarManager(map[carId]Car)
- DriverManager(map[driverId]Driver)
- UserManager(map[userId]User)
- ReservationManager(map[reservationId]Reservation)


Phase 3
Relationships:
- CarManager manages Car entities (CRUD, search, reserve by date range).
- DriverManager manages Driver entities.
- UserManager manages User entities.
- ReservationManager manages Reservation entities (store, get, delete).
- PaymentGateway handles payment processing (strategy pattern — Razorpay, Stripe).
- CarRentalSystemImpl is a facade that coordinates CarManager, UserManager, DriverManager, ReservationManager, and PaymentGateway.


Phase 4
Core Data Structures:
- Maps for efficient lookups by carId, driverId, userId, reservationId.
- []DateRange on each Car for availability checking via interval overlap.
- sync.RWMutex on every manager and on Car for concurrent access.
- atomic.AddInt64 for ID generation (car, driver, user, reservation).
- No channels — availability is determined by date overlap, not by busy/idle simulation state.


Phase 5
Public API:
- RegisterCar(model, year, licensePlate, carType, rentalPricePerDay, driverId) (carId, error)
- RegisterDriver(license) driverId
- RegisterUser(name, contact) userId
- ChangeRentalPrice(carId, newPrice) error
- ReserveCar(userId, startDate, endDate, paymentMethod) (Reservation, error)
- CancelReservation(reservationId) error
- ModifyReservation(reservationId, newStartDate, newEndDate) error
- SearchCars(carType, minPrice, maxPrice, startDate, endDate) ([]*Car, error)


Design Patterns:
- Strategy: PaymentGateway interface with Razorpay/Stripe implementations.
- Facade: CarRentalSystemImpl coordinates multiple managers behind a single interface.
- Manager: Each entity type has its own manager with mutex-protected map.


Concurrency:
- CarManager.mu (write lock) serializes ReserveCar — finds cheapest available car and synchronously marks it reserved.
- Car.mu protects reservations slice and rentalPricePerDay.
- ReservationManager.mu protects reservations map.
- Payment is processed OUTSIDE all locks — no lock held during long operations.
- Rollback: if payment fails, car's date range is released.
- ModifyReservation: release old dates, reserve new dates, rollback to old if new unavailable.
