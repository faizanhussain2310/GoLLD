package ticket

import "time"

type TicketService struct {
	repository *TicketRepository
}

func NewTicketService(repository *TicketRepository) *TicketService {
	return &TicketService{repository: repository}
}

func (ts *TicketService) CreateTicket(id, userId, parkingSpotId string, entryTime time.Time) (*Ticket, error) {
	ticket := &Ticket{
		Id:        id,
		UserId:    userId,
		ParkingSpotId: parkingSpotId,
		EntryTime: entryTime,
	}
	err := ts.repository.save(ticket)
	if err != nil {
		return nil, err
	}
	return ticket, nil
}

func (ts *TicketService) GetTicket(id string) (*Ticket, error) {
	ticket, err := ts.repository.get(id)
	if err != nil {
		return nil, err
	}
	return ticket, nil
}

func (ts *TicketService) DeleteTicket(id string) error {
	return ts.repository.delete(id)
}

func (ts *TicketService) InputExitTime(id string) error {
	err := ts.repository.insertExitTime(id)
	return err
}
