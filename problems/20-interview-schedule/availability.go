package main

import (
	"sync"
	"time"

	"github.com/google/uuid"
)

const (
	dateLayout = "2006-01-02"
	timeLayout = "15:04"
)

type Availability struct {
	ID            uuid.UUID
	InterviewerID uuid.UUID
	Date          time.Time
	StartTime     time.Time
	EndTime       time.Time
}

func NewAvailability(interviewerID uuid.UUID, date, startTime, endTime string) (*Availability, error) {
	parsedDate, err := time.Parse(dateLayout, date)
	if err != nil {
		return nil, ErrInvalidDate
	}
	start, err := time.Parse(timeLayout, startTime)
	if err != nil {
		return nil, ErrInvalidTime
	}
	end, err := time.Parse(timeLayout, endTime)
	if err != nil {
		return nil, ErrInvalidTime
	}
	if !end.After(start) {
		return nil, ErrInvalidTimeRange
	}

	at := func(t time.Time) time.Time {
		return time.Date(parsedDate.Year(), parsedDate.Month(), parsedDate.Day(),
			t.Hour(), t.Minute(), 0, 0, time.UTC)
	}
	return &Availability{
		ID:            uuid.New(),
		InterviewerID: interviewerID,
		Date:          parsedDate,
		StartTime:     at(start),
		EndTime:       at(end),
	}, nil
}

type Slot struct {
	ID            uuid.UUID
	InterviewerID uuid.UUID
	CandidateID   uuid.UUID
	Date          time.Time
	StartTime     time.Time
	EndTime       time.Time
}

type AvailabilityManager struct {
	mu            sync.RWMutex
	slots         map[uuid.UUID]*Slot
	availabilites map[uuid.UUID]*Availability
}

func NewAvailabilityManager() *AvailabilityManager {
	return &AvailabilityManager{
		slots:         make(map[uuid.UUID]*Slot),
		availabilites: make(map[uuid.UUID]*Availability),
	}
}

func (am *AvailabilityManager) AddAvailability(interviewerID uuid.UUID, date, startTime, endTime string) (uuid.UUID, error) {
	availability, err := NewAvailability(interviewerID, date, startTime, endTime)
	if err != nil {
		return uuid.Nil, err
	}
	am.mu.Lock()
	defer am.mu.Unlock()
	am.availabilites[availability.ID] = availability
	return availability.ID, nil
}

func (am *AvailabilityManager) GetAvailability(id uuid.UUID) (*Availability, error) {
	am.mu.RLock()
	defer am.mu.RUnlock()
	availability, ok := am.availabilites[id]
	if !ok {
		return nil, ErrAvailabilityNotFound
	}
	copyAvailability := *availability
	return &copyAvailability, nil
}

func (am *AvailabilityManager) GetAvailableSlots(date string, nDays int) ([]*Slot, error) {
	am.mu.RLock()
	defer am.mu.RUnlock()

	slots := make([]*Slot, 0)
	target, err := time.Parse(dateLayout, date)
	if err != nil {
		return nil, ErrInvalidDate
	}
	end := target.AddDate(0, 0, nDays)

	for _, available := range am.availabilites {
		if (available.Date.Equal(target) || available.Date.After(target)) && available.Date.Before(end) {
			slots = append(slots, &Slot{
				ID:            available.ID,
				InterviewerID: available.InterviewerID,
				Date:          available.Date,
				StartTime:     available.StartTime,
				EndTime:       available.EndTime,
			})
		}
	}
	return slots, nil
}

func (am *AvailabilityManager) BookSlot(availabilityID, candidateID uuid.UUID) (uuid.UUID, error) {
	am.mu.Lock()
	defer am.mu.Unlock()
	availability, ok := am.availabilites[availabilityID]
	if !ok {
		return uuid.Nil, ErrAvailabilityNotFound
	}

	slot := &Slot{
		ID:            uuid.New(),
		InterviewerID: availability.InterviewerID,
		CandidateID:   candidateID,
		Date:          availability.Date,
		StartTime:     availability.StartTime,
		EndTime:       availability.EndTime,
	}
	am.slots[slot.ID] = slot
	delete(am.availabilites, availabilityID)
	return slot.ID, nil
}

func (am *AvailabilityManager) UpdateAvailability(availabilityID uuid.UUID, date, startTime, endTime string) (bool, error) {
	am.mu.Lock()
	defer am.mu.Unlock()
	availability, ok := am.availabilites[availabilityID]
	if !ok {
		return false, ErrAvailabilityNotFound
	}
	updated, err := NewAvailability(availability.InterviewerID, date, startTime, endTime)
	if err != nil {
		return false, err
	}
	availability.Date = updated.Date
	availability.StartTime = updated.StartTime
	availability.EndTime = updated.EndTime
	return true, nil
}

func (am *AvailabilityManager) CancelAvailability(availabilityID uuid.UUID) (bool, error) {
	am.mu.Lock()
	defer am.mu.Unlock()
	_, ok := am.availabilites[availabilityID]
	if !ok {
		return false, ErrAvailabilityNotFound
	}
	delete(am.availabilites, availabilityID)
	return true, nil
}
