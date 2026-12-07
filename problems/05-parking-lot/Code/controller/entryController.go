package controller

import (
	"parking-lot/feesGenerator"
	"parking-lot/parkingLot"
	"parking-lot/parkingSpot"
	"parking-lot/payment"
	"parking-lot/ticket"
	"parking-lot/vehicle"
	"parking-lot/user"
	"time"
)

type EntryController struct {
	parkingLotService *parkingLot.ParkingLotService
	parkingSpotService *parkingSpot.ParkingSpotService
	ticketService *ticket.TicketService
	paymentService *payment.PaymentService
	vehicleService *vehicle.VehicleService
	userService *user.UserService
	feesGenerator *feesgenerator.FeesGenerator
}

func NewEntryController(parkingLotService *parkingLot.ParkingLotService, parkingSpotService *parkingSpot.ParkingSpotService, ticketService *ticket.TicketService, paymentService *payment.PaymentService, vehicleService *vehicle.VehicleService, userService *user.UserService, feesGenerator *feesgenerator.FeesGenerator) *EntryController {
	return &EntryController{
		parkingLotService: parkingLotService,
		parkingSpotService: parkingSpotService,
		ticketService: ticketService,
		paymentService: paymentService,
		vehicleService: vehicleService,
		userService: userService,
		feesGenerator: feesGenerator,
	}
}

// Facade Pattern
func (ec *EntryController) HandleEntry(parkingLotID string, vehicle *vehicle.Vehicle, user *user.User) (*ticket.Ticket, error) {
	// Find parkingLot
	parkingLot, err := ec.parkingLotService.GetParkingLot(parkingLotID)
	if err != nil {
		return nil, err
	}
	
	// Find Parking Spot
	parkingSpot, err := ec.parkingLotService.GetValidParkingSpot(parkingLot, vehicle.VehicleType)
	if err != nil {
		return nil, err
	}

	// Assign Parking Spot
	err = ec.parkingSpotService.AddVehicleToParkingSpot(parkingSpot.Id, vehicle)
	if err != nil {
		return nil, err
	}

	// Generate Ticket
	ticket, err := ec.ticketService.CreateTicket(vehicle.Id, parkingSpot.Id, user.Id, time.Now())
	if err != nil {
		return nil, err
	}
	
	return ticket, nil
}
