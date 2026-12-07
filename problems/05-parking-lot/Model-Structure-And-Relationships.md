Architecture Layers: 
Client -> Controller -> Service -> Repository -> Database


Controllers: 
1. EntryPointController
- EntryResult enterVehicle(license, vehicleType)

2. ExitPointController
- ExitResult exitVehicle(receiptId)

3. AdminController
- void addParkingLot(parkingLotId, name)
- void addParkingLevel(parkingLevel, parkingLotId)
- void addParkingSpot(parkingLevelId)
- void removeParkingSpot(parkingLevelId, parkingSpotId)
- void removeParkingLevel(parkingLevelId)
- ParkingView getParkingView(parkingLotId)


Services:
1. ParkingLotService
- void createParkingLot(parkingLotId, name)
- void deleteParkingLot(parkingLotId)
- ParkingLotView getParkingLotView(parkingLotId)
- void addParkingLevel(parkingLevelId, parkingLotId)
- void removeParkingLevel(parkingLevelId, parkingLotId)
- ParkingSpotView getValidParkingSpotView(parkingLotId, vehicleType)

2. ParkingLevelService
- void addParkingLevel(parkingLevel, parkingLotId)
- void removeParkingLevel(parkingLevelId)
- ParkingLevelView getParkingLevelView(parkingLevelId)
- void addParkingSpot(parkingLevelId, parkingSpotId)
- void removeParkingSpot(parkingLevelId, parkingSpotId)

3. ParkingSpotService
- void addParkingSpot(parkingSpotId)
- void removeParkingSpot(parkingSpotId)
- ParkingSpotView getParkingSpotView(parkingSpotId)
- boolean isParkingSpotAvailable(parkingSpotId)

4. VehicleService
- void parkVehicle(license, vehicleType, parkingSpotId)
- void removeVehicle(parkingSpotId)
- VehicleView getVehicleView(parkingSpotId)

5. UserService
- void registerUser(id, name, vehicleId)
- UserView getUserView(id)

6. TicketService
- void generateTicket(userId, parkingSpotId)
- void deleteTicket(ticketId)
- TicketView getTicketView(ticketId)
- void inputExitTime(ticketId, exitTime)

7. PaymentService
- void addPayment(ticketId)
- void processPayment(ticketId)
- void deletePayment(ticketId)
- PaymentView getPaymentView(ticketId)

8. ReceiptService
- void generateReceipt(ticketId, paymentId)
- ReceiptView getReceiptView(receiptId)
- void deleteReceipt(receiptId)

9. FeesGenerator
- void calculateFees(ticketId)


Repository: 
1. ParkingLotRepository
- void saveParkingLot(parkingLotId, name)
- void deleteParkingLot(parkingLotId)
- ParkingLot findParkingLot(parkingLotId)
- void addParkingLevel(parkingLevelId, parkingLotId)
- void removeParkingLevel(parkingLevelId, parkingLotId)

2. ParkingLevelRepository
- void saveParkingLevel(parkingLevelId)
- void deleteParkingLevel(parkingLevelId)
- ParkingLevel findParkingLevel(parkingLevelId)
- void addParkingSpot(parkingLevelId, parkingSpotId)
- void removeParkingSpot(parkingLevelId, parkingSpotId)

3. ParkingSpotRepository
- void saveParkingSpot(parkingSpotId)
- void deleteParkingSpot(parkingSpotId)
- ParkingSpot findParkingSpot(parkingSpotId)
- bool parkingSlotAvailable(parkingSpotId)
- void AddVehicleToParkingSpot(parkingSpotId, vehicle)
- void RemoveVehicleFromParkingSpot(parkingSpotId)

4. VehicleRepository
- void saveVehicle(vehicleId, license, vehicleType)
- void deleteVehicle(vehicleId)
- Vehicle findVehicle(vehicleId)

5. UserRepository
- void saveUser(userId, name, vehicleId)
- void deleteUser(userId)
- User findUser(userId)

6. TicketRepository
- void saveTicket(ticketId, userId, parkingSpotId)
- void deleteTicket(ticketId)
- Ticket findTicket(ticketId)
- void insertExitTime(ticketId)

7. PaymentRepository
- void savePayment(paymentId, ticketId, amount)
- void deletePayment(paymentId)
- Payment findPayment(paymentId)

8. ReceiptRepository
- void saveReceipt(receiptId, ticketId, paymentId)
- void deleteReceipt(receiptId)
- Receipt findReceipt(receiptId)

9. FeeRepository
- void saveFee(feeId, ticketId, amount)
- void deleteFee(feeId)
- Fee findFee(feeId)