package main

import (
	"math"
	"sync"
	"sync/atomic"
	"time"
)

type CarType string

const (
	SEDAN     CarType = "sedan"
	SUV       CarType = "suv"
	HATCHBACK CarType = "hatchback"
)

var carIDCounter int64
var reservationIDCounter int64

type DateRange struct {
	start time.Time
	end   time.Time
}

type Car struct {
	id                int64
	model             string
	year              int64
	licensePlate      string
	carType           CarType
	rentalPricePerDay float64
	driverId          int64
	reservations      []DateRange
	mu                sync.RWMutex
}

func NewCar(model string, year int64, licensePlate string, carType CarType, rentalPricePerDay float64, driverId int64) *Car {
	id := atomic.AddInt64(&carIDCounter, 1)
	return &Car{
		id:                id,
		model:             model,
		year:              year,
		licensePlate:      licensePlate,
		carType:           carType,
		rentalPricePerDay: rentalPricePerDay,
		driverId:          driverId,
	}
}

func (c *Car) GetId() int64 {
	return c.id
}

func (c *Car) GetRentalPricePerDay() float64 {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.rentalPricePerDay
}

func (c *Car) ChangeRentalPrice(newPrice float64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.rentalPricePerDay = newPrice
}

func (c *Car) isAvailableLocked(start, end time.Time) bool {
	for _, r := range c.reservations {
		if start.Before(r.end) && end.After(r.start) {
			return false
		}
	}
	return true
}

func (c *Car) IsAvailable(start, end time.Time) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.isAvailableLocked(start, end)
}

func (c *Car) Reserve(start, end time.Time) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.isAvailableLocked(start, end) {
		return false
	}
	c.reservations = append(c.reservations, DateRange{start: start, end: end})
	return true
}

func (c *Car) Release(start, end time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for i, r := range c.reservations {
		if r.start.Equal(start) && r.end.Equal(end) {
			c.reservations = append(c.reservations[:i], c.reservations[i+1:]...)
			return
		}
	}
}

type CarManager struct {
	cars map[int64]*Car
	mu   sync.RWMutex
}

func NewCarManager() *CarManager {
	return &CarManager{
		cars: make(map[int64]*Car),
	}
}

func (cm *CarManager) AddCar(model string, year int64, licensePlate string, carType CarType, rentalPricePerDay float64, driverId int64) int64 {
	cm.mu.Lock()
	defer cm.mu.Unlock()
	car := NewCar(model, year, licensePlate, carType, rentalPricePerDay, driverId)
	cm.cars[car.id] = car
	return car.id
}

func (cm *CarManager) GetCar(id int64) (*Car, bool) {
	cm.mu.RLock()
	defer cm.mu.RUnlock()
	car, ok := cm.cars[id]
	return car, ok
}

func (cm *CarManager) ChangeRentalPrice(carId int64, newPrice float64) error {
	cm.mu.Lock()
	defer cm.mu.Unlock()
	car, ok := cm.cars[carId]
	if !ok {
		return ErrInvalidCarID
	}
	car.ChangeRentalPrice(newPrice)
	return nil
}

func (cm *CarManager) ReserveCar(userId int64, start, end time.Time) (Reservation, bool) {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	carId, bestPrice := int64(-1), math.MaxFloat64

	for _, car := range cm.cars {
		if car.IsAvailable(start, end) {
			price := car.GetRentalPricePerDay()
			if price < bestPrice {
				carId = car.id
				bestPrice = price
			}
		}
	}

	if carId == -1 {
		return Reservation{}, false
	}

	car := cm.cars[carId]
	if !car.Reserve(start, end) {
		return Reservation{}, false
	}

	days := int(end.Sub(start).Hours() / 24)
	if days <= 0 {
		days = 1
	}

	return Reservation{
		id:        atomic.AddInt64(&reservationIDCounter, 1),
		cost:      bestPrice * float64(days),
		userId:    userId,
		carId:     carId,
		driverId:  car.driverId,
		startDate: start,
		endDate:   end,
	}, true
}

func (cm *CarManager) ReserveCarForDates(carId int64, start, end time.Time) bool {
	cm.mu.RLock()
	defer cm.mu.RUnlock()
	car, ok := cm.cars[carId]
	if !ok {
		return false
	}
	return car.Reserve(start, end)
}

func (cm *CarManager) CancelReservation(carId int64, start, end time.Time) error {
	cm.mu.RLock()
	defer cm.mu.RUnlock()
	car, ok := cm.cars[carId]
	if !ok {
		return ErrInvalidCarID
	}
	car.Release(start, end)
	return nil
}

func (cm *CarManager) SearchCars(carType CarType, minPrice, maxPrice float64, start, end time.Time) []*Car {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	var result []*Car
	for _, car := range cm.cars {
		price := car.GetRentalPricePerDay()
		if carType != "" && car.carType != carType {
			continue
		}
		if price < minPrice || price > maxPrice {
			continue
		}
		if !car.IsAvailable(start, end) {
			continue
		}
		result = append(result, car)
	}
	return result
}

type Reservation struct {
	id        int64
	cost      float64
	userId    int64
	carId     int64
	driverId  int64
	startDate time.Time
	endDate   time.Time
}
