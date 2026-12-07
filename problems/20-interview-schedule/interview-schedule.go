package main

import "github.com/google/uuid"

type InterviewSchedule interface {
	AddInterviewer(name, email string) uuid.UUID
	AddCandidate(name, email string) uuid.UUID
	AddAvailability(interviewerId uuid.UUID, date string, start_time, end_time string) (uuid.UUID, error)
	ShowAvailableSlots(day string, n_day int) ([]*Slot, error)
	BookSlot(availabilityId uuid.UUID, candidateId uuid.UUID) (uuid.UUID, error)
	CancelSlot(availabilityId uuid.UUID) (bool, error)
	UpdateSlot(availabilityId uuid.UUID, date, start_time, end_time string) (bool, error)
}

var _ InterviewSchedule = (*InterviewScheduleImpl)(nil)

type InterviewScheduleImpl struct {
	candidateManager *CandidateManager
	interviewerManager *InterviewerManager
	availabilityManager *AvailabilityManager
}

func NewInterviewScheduleImpl() *InterviewScheduleImpl {
	return &InterviewScheduleImpl{
		candidateManager: NewCandidateManager(),
		interviewerManager: NewInterviewerManager(),
		availabilityManager: NewAvailabilityManager(),
	}
}

func (i *InterviewScheduleImpl) AddInterviewer(name, email string) uuid.UUID {
	return i.interviewerManager.AddInterviewer(name, email)
}

func (i *InterviewScheduleImpl) AddCandidate(name, email string) uuid.UUID {
	return i.candidateManager.AddCandidate(name, email)
}

func (i *InterviewScheduleImpl) AddAvailability(interviewerId uuid.UUID, date string, start_time, end_time string) (uuid.UUID, error) {
	return i.availabilityManager.AddAvailability(interviewerId, date, start_time, end_time)
}

func (i *InterviewScheduleImpl) ShowAvailableSlots(day string, n_day int) ([]*Slot, error) {
	return i.availabilityManager.GetAvailableSlots(day, n_day)
}

func (i *InterviewScheduleImpl) BookSlot(availabilityId uuid.UUID, candidateId uuid.UUID) (uuid.UUID, error) {
	return i.availabilityManager.BookSlot(availabilityId, candidateId)
}

func (i *InterviewScheduleImpl) CancelSlot(availabilityId uuid.UUID) (bool, error) {
	return i.availabilityManager.CancelAvailability(availabilityId)
}

func (i *InterviewScheduleImpl) UpdateSlot(availabilityId uuid.UUID, date, start_time, end_time string) (bool, error) {
	return i.availabilityManager.UpdateAvailability(availabilityId, date, start_time, end_time)
}
