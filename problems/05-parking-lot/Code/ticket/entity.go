package ticket

import "time"

type Ticket struct {
	Id        string
	UserId    string
	ParkingSpotId string
	EntryTime time.Time
	ExitTime  time.Time
}