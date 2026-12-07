package main

import "time"

type CarRentalSystem interface {
	RegisterCar(model string, year int64, licensePlate string, carType CarType, rentalPricePerDay float64, driverId int64) (int64, error)
	RegisterDriver(license string) int64
	RegisterUser(name, contact string) int64
	ChangeRentalPrice(carId int64, newPrice float64) error
	ReserveCar(userId int64, startDate, endDate time.Time, paymentMethod PaymentMethod) (Reservation, error)
	CancelReservation(reservationId int64) error
	ModifyReservation(reservationId int64, newStartDate, newEndDate time.Time) error
	SearchCars(carType CarType, minPrice, maxPrice float64, startDate, endDate time.Time) ([]*Car, error)
}

type CarRentalSystemImpl struct {
	carManager         *CarManager
	driverManager      *DriverManager
	userManager         *UserManager
	reservationManager *ReservationManager
	paymentGateway      PaymentGateway
}

var _ CarRentalSystem = (*CarRentalSystemImpl)(nil)

func NewCarRentalSystem(paymentGateway PaymentGateway) *CarRentalSystemImpl {
	return &CarRentalSystemImpl{
		carManager:         NewCarManager(),
		driverManager:      NewDriverManager(),
		userManager:        NewUserManager(),
		reservationManager: NewReservationManager(),
		paymentGateway:      paymentGateway,
	}
}

func (c *CarRentalSystemImpl) RegisterCar(model string, year int64, licensePlate string, carType CarType, rentalPricePerDay float64, driverId int64) (int64, error) {
	if _, ok := c.driverManager.GetDriver(driverId); !ok {
		return 0, ErrInvalidDriverID
	}
	if rentalPricePerDay <= 0 {
		return 0, ErrInvalidPrice
	}
	if licensePlate == "" {
		return 0, ErrInvalidLicensePlate
	}
	carId := c.carManager.AddCar(model, year, licensePlate, carType, rentalPricePerDay, driverId)
	return carId, nil
}

func (c *CarRentalSystemImpl) RegisterDriver(license string) int64 {
	return c.driverManager.AddDriver(license)
}

func (c *CarRentalSystemImpl) RegisterUser(name, contact string) int64 {
	return c.userManager.AddUser(name, contact)
}

func (c *CarRentalSystemImpl) ChangeRentalPrice(carId int64, newPrice float64) error {
	return c.carManager.ChangeRentalPrice(carId, newPrice)
}

func (c *CarRentalSystemImpl) ReserveCar(userId int64, startDate, endDate time.Time, paymentMethod PaymentMethod) (Reservation, error) {
	if _, ok := c.userManager.GetUser(userId); !ok {
		return Reservation{}, ErrInvalidUserID
	}

	reservation, ok := c.carManager.ReserveCar(userId, startDate, endDate)
	if !ok {
		return Reservation{}, ErrCarReservationNotPossible
	}

	err := c.paymentGateway.ProcessPayment(reservation.cost, paymentMethod)
	if err != nil {
		c.carManager.CancelReservation(reservation.carId, startDate, endDate)
		return Reservation{}, err
	}

	r := reservation
	c.reservationManager.Add(&r)
	return r, nil
}

func (c *CarRentalSystemImpl) CancelReservation(reservationId int64) error {
	reservation, ok := c.reservationManager.Get(reservationId)
	if !ok {
		return ErrReservationNotFound
	}
	c.carManager.CancelReservation(reservation.carId, reservation.startDate, reservation.endDate)
	return c.reservationManager.Delete(reservationId)
}

func (c *CarRentalSystemImpl) ModifyReservation(reservationId int64, newStartDate, newEndDate time.Time) error {
	reservation, ok := c.reservationManager.Get(reservationId)
	if !ok {
		return ErrReservationNotFound
	}

	c.carManager.CancelReservation(reservation.carId, reservation.startDate, reservation.endDate)

	if !c.carManager.ReserveCarForDates(reservation.carId, newStartDate, newEndDate) {
		c.carManager.ReserveCarForDates(reservation.carId, reservation.startDate, reservation.endDate)
		return ErrCarReservationNotPossible
	}

	car, ok := c.carManager.GetCar(reservation.carId)
	if !ok {
		return ErrInvalidCarID
	}

	reservation.startDate = newStartDate
	reservation.endDate = newEndDate
	days := int(newEndDate.Sub(newStartDate).Hours() / 24)
	if days <= 0 {
		days = 1
	}
	reservation.cost = car.GetRentalPricePerDay() * float64(days)
	return nil
}

func (c *CarRentalSystemImpl) SearchCars(carType CarType, minPrice, maxPrice float64, startDate, endDate time.Time) ([]*Car, error) {
	return c.carManager.SearchCars(carType, minPrice, maxPrice, startDate, endDate), nil
}
