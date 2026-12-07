package controller

import (
	"errors"
	"parking-lot/feesGenerator"
	"parking-lot/parkingSpot"
	"parking-lot/payment"
	"parking-lot/receipt"
	"parking-lot/ticket"
)

type ExitController struct {
	ticketService *ticket.TicketService
	parkingSpotService *parkingSpot.ParkingSpotService
	feesGenerator *feesgenerator.FeesGenerator
	paymentService *payment.PaymentService
	receiptService *receipt.ReceiptService
}

func NewExitController(ticketService *ticket.TicketService, parkingSpotService *parkingSpot.ParkingSpotService, feesGenerator *feesgenerator.FeesGenerator, paymentService *payment.PaymentService, receiptService *receipt.ReceiptService) *ExitController {
	return &ExitController{
		ticketService: ticketService,
		parkingSpotService: parkingSpotService,
		feesGenerator: feesGenerator,
		paymentService: paymentService,
		receiptService: receiptService,
	}
}

// Facade Pattern
func (ec *ExitController) HandleExit(ticket ticket.Ticket) (*receipt.Receipt, error) {
	// Validate ticket
	if ticket.Id == "" {
		return nil, errors.New("ticket is nil")
	}

	// Update ticket exit time
	err := ec.ticketService.InputExitTime(ticket.Id)
	if err != nil {
		return nil, err
	}

	// Generate Payment
	totalAmount := ec.feesGenerator.CalculateFees(ticket.EntryTime, ticket.ExitTime)

	// Generate Payment
	payment, err := ec.paymentService.CreatePayment(ticket.Id, totalAmount)
	if err != nil {
		return nil, err
	}

	// Generate Receipt
	receipt, err := ec.receiptService.GenerateReceipt(payment.Id, ticket.Id)
	if err != nil {
		return nil, err
	}

	// Empty The Parking Spot 
	err = ec.parkingSpotService.RemoveVehicleFromParkingSpot(ticket.ParkingSpotId)
	if err != nil {
		return nil, err
	}

	return receipt, nil
}
