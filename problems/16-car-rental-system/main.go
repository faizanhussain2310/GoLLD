package main

import (
	"errors"
	"fmt"
	"time"
)

func main() {
	gateway := NewRazorpayGateway("key", "secret")
	system := NewCarRentalSystem(gateway)

	fmt.Println("=== Register Driver ===")
	driverId := system.RegisterDriver("DL-12345")
	fmt.Printf("Driver registered: %d\n", driverId)

	driverId2 := system.RegisterDriver("DL-67890")
	fmt.Printf("Driver registered: %d\n", driverId2)

	fmt.Println("\n=== Register User ===")
	userId := system.RegisterUser("John Doe", "john@example.com")
	fmt.Printf("User registered: %d\n", userId)

	userId2 := system.RegisterUser("Jane Smith", "jane@example.com")
	fmt.Printf("User registered: %d\n", userId2)

	fmt.Println("\n=== Register Car ===")
	carId1, err := system.RegisterCar("Toyota", 2022, "ABC123", SEDAN, 50.0, driverId)
	if err != nil {
		fmt.Printf("Error registering car 1: %v\n", err)
	} else {
		fmt.Printf("Car registered: %d\n", carId1)
	}

	carId2, err := system.RegisterCar("Honda", 2021, "XYZ789", SUV, 70.0, driverId2)
	if err != nil {
		fmt.Printf("Error registering car 2: %v\n", err)
	} else {
		fmt.Printf("Car registered: %d\n", carId2)
	}

	carId3, err := system.RegisterCar("Ford", 2023, "DEF456", SEDAN, 45.0, driverId)
	if err != nil {
		fmt.Printf("Error registering car 3: %v\n", err)
	} else {
		fmt.Printf("Car registered: %d\n", carId3)
	}

	fmt.Println("\n=== Register Car with Invalid Driver (should fail) ===")
	_, err = system.RegisterCar("Fake", 2020, "FAKE001", SEDAN, 30.0, 9999)
	fmt.Printf("Result: %v\n", err)

	fmt.Println("\n=== Register Car with Invalid Price (should fail) ===")
	_, err = system.RegisterCar("Cheap", 2020, "CHEAP01", SEDAN, -10.0, driverId)
	fmt.Printf("Result: %v\n", err)

	fmt.Println("\n=== Search Cars (SEDAN, 0-100, available dates) ===")
	startDate := time.Date(2026, 8, 10, 0, 0, 0, 0, time.UTC)
	endDate := time.Date(2026, 8, 13, 0, 0, 0, 0, time.UTC)
	cars, err := system.SearchCars(SEDAN, 0, 100, startDate, endDate)
	if err != nil {
		fmt.Printf("Search error: %v\n", err)
	} else {
		for _, car := range cars {
			fmt.Printf("  Car %d: %s, $%.2f/day, type=%s\n", car.GetId(), car.model, car.GetRentalPricePerDay(), car.carType)
		}
	}

	fmt.Println("\n=== Reserve Car (happy path) ===")
	reservation, err := system.ReserveCar(userId, startDate, endDate, UPI)
	if err != nil {
		fmt.Printf("Reservation error: %v\n", err)
	} else {
		fmt.Printf("Reservation %d: carId=%d, cost=$%.2f, driverId=%d\n", reservation.id, reservation.carId, reservation.cost, reservation.driverId)
	}

	fmt.Println("\n=== Search Cars After Reservation (should show fewer) ===")
	cars, _ = system.SearchCars(SEDAN, 0, 100, startDate, endDate)
	for _, car := range cars {
		fmt.Printf("  Car %d: %s, $%.2f/day\n", car.GetId(), car.model, car.GetRentalPricePerDay())
	}

	fmt.Println("\n=== Reserve Car with Overlapping Dates on Same Car ===")
	overlapStart := time.Date(2026, 8, 12, 0, 0, 0, 0, time.UTC)
	overlapEnd := time.Date(2026, 8, 15, 0, 0, 0, 0, time.UTC)
	_, err = system.ReserveCar(userId2, overlapStart, overlapEnd, UPI)
	if err != nil {
		fmt.Printf("Result (expected different car or fail): %v\n", err)
	} else {
		fmt.Printf("Result: succeeded with different car (correct — car 3 booked, car 1 available)\n")
	}

	fmt.Println("\n=== Reserve Car with Non-Overlapping Dates (should succeed) ===")
	nonOverlapStart := time.Date(2026, 8, 14, 0, 0, 0, 0, time.UTC)
	nonOverlapEnd := time.Date(2026, 8, 16, 0, 0, 0, 0, time.UTC)
	reservation2, err := system.ReserveCar(userId2, nonOverlapStart, nonOverlapEnd, UPI)
	if err != nil {
		fmt.Printf("Reservation error: %v\n", err)
	} else {
		fmt.Printf("Reservation %d: carId=%d, cost=$%.2f\n", reservation2.id, reservation2.carId, reservation2.cost)
	}

	fmt.Println("\n=== Reserve Car with Invalid User (should fail) ===")
	_, err = system.ReserveCar(9999, startDate, endDate, UPI)
	fmt.Printf("Result: %v\n", err)

	fmt.Println("\n=== Change Rental Price ===")
	err = system.ChangeRentalPrice(carId3, 55.0)
	fmt.Printf("Change price result: %v\n", err)

	err = system.ChangeRentalPrice(9999, 55.0)
	fmt.Printf("Change price invalid car: %v\n", err)

	fmt.Println("\n=== Modify Reservation (extend dates) ===")
	newStart := time.Date(2026, 8, 10, 0, 0, 0, 0, time.UTC)
	newEnd := time.Date(2026, 8, 15, 0, 0, 0, 0, time.UTC)
	err = system.ModifyReservation(reservation.id, newStart, newEnd)
	if err != nil {
		fmt.Printf("Modify error: %v\n", err)
	} else {
		fmt.Printf("Reservation %d modified to %s - %s\n", reservation.id, newStart.Format("2006-01-02"), newEnd.Format("2006-01-02"))
	}

	fmt.Println("\n=== Cancel Reservation ===")
	err = system.CancelReservation(reservation.id)
	fmt.Printf("Cancel result: %v\n", err)

	err = system.CancelReservation(reservation.id)
	fmt.Printf("Cancel again (should fail): %v\n", err)

	fmt.Println("\n=== Search After Cancel (car should be available again) ===")
	cars, _ = system.SearchCars(SEDAN, 0, 100, startDate, endDate)
	for _, car := range cars {
		fmt.Printf("  Car %d: %s, $%.2f/day\n", car.GetId(), car.model, car.GetRentalPricePerDay())
	}

	fmt.Println("\n=== Concurrent Reservation Test ===")
	system2 := NewCarRentalSystem(NewStripeGateway("key2", "secret2"))
	drvId := system2.RegisterDriver("DL-CONCURRENT")
	uid := system2.RegisterUser("Concurrent User", "concurrent@test.com")
	system2.RegisterCar("BMW", 2023, "BMW001", SEDAN, 60.0, drvId)

	concurrentStart := time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC)
	concurrentEnd := time.Date(2026, 9, 3, 0, 0, 0, 0, time.UTC)

	results := make(chan error, 5)
	for i := 0; i < 5; i++ {
		go func() {
			_, err := system2.ReserveCar(uid, concurrentStart, concurrentEnd, UPI)
			results <- err
		}()
	}
	successCount := 0
	for i := 0; i < 5; i++ {
		err := <-results
		if err == nil {
			successCount++
		} else if errors.Is(err, ErrCarReservationNotPossible) {
			fmt.Printf("  Goroutine: correctly blocked (no car available)\n")
		} else {
			fmt.Printf("  Goroutine: unexpected error: %v\n", err)
		}
	}
	fmt.Printf("Concurrent test: %d succeeded (expected 1)\n", successCount)

	fmt.Println("\n=== All tests complete ===")
}
