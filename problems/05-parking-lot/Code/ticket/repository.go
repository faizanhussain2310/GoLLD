package ticket

import (
	"errors"
	"time"
)

var (
	ErrTicketAlreadyExists = errors.New("ticket already exists")
	ErrTicketNotFound      = errors.New("ticket not found")
)

type TicketRepository struct {
	store map[string]*Ticket
}

func NewTicketRepository() *TicketRepository {
	return &TicketRepository{
		store: make(map[string]*Ticket),
	}
}

func (tr *TicketRepository) save(ticket *Ticket) error {
	if _, ok := tr.store[ticket.Id]; ok {
		return ErrTicketAlreadyExists
	}
	tr.store[ticket.Id] = ticket
	return nil
}

func (tr *TicketRepository) delete(ticketId string) error {
	if _, ok := tr.store[ticketId]; !ok {
		return ErrTicketNotFound
	}
	delete(tr.store, ticketId)
	return nil
}

func (tr *TicketRepository) get(ticketId string) (*Ticket, error) {
	if ticket, ok := tr.store[ticketId]; !ok {
		return nil, ErrTicketNotFound
	} else {
		return ticket, nil
	}
}

func (tr *TicketRepository) insertExitTime(ticketId string) error {
	ticket, ok := tr.store[ticketId]
	if !ok {
		return ErrTicketNotFound
	}
	if ticket.ExitTime.IsZero() {
		return ErrTicketAlreadyExists
	}
	ticket.ExitTime = time.Now()
	tr.store[ticketId] = ticket
	return nil
}
