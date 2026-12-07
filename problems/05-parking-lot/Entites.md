Entities: 

1. Parking Lot
- ID [Primary Key]
- Name 
- List<ParkingLevels>


2. Parking Level
- ID [Primary Key]
- Parking Lot ID [Foreign Key]
- Level Number
- List<ParkingSpots>


3. Parking Spot
- ID [Primary Key]
- Parking Level ID [Foreign Key]
- Vehicle Type [Enum]
- Vehicle ID [Foreign Key]


4. Vehicle
- ID [Primary Key]
- License Plate 
- Vehicle Type


5. User
- ID [Primary Key]
- Name
- Vehicle ID [Foreign Key]


6. Ticket
- ID [Primary Key]
- User ID [Foreign Key]
- Parking Spot ID [Foreign Key]
- Entry Time
- Exit Time


7. Payment
- ID [Primary Key]
- Ticket ID [Foreign Key]
- Amount


8. Receipt
- ID [Primary Key]
- Payment ID [Foreign Key]
- Ticket ID [Foreign Key]


9. FeesGenerator
- StaticRate
- HourlyRate


10. Vehicle Type [Enum]
- Bike
- Car
- Truck
