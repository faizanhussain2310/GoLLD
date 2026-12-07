package main

import (
	"sync"
	"github.com/google/uuid"
)

type Interviewer struct {
	id   uuid.UUID
	name string
	email string
}

func AddInterviewer(name string, email string) *Interviewer {
	return &Interviewer{
		id: uuid.New(),
		name: name,
		email: email,
	}
}

type InterviewerManager struct {
	mu           sync.RWMutex
	interviewers map[uuid.UUID]*Interviewer
}

func NewInterviewerManager() *InterviewerManager {
	return &InterviewerManager{
		interviewers: make(map[uuid.UUID]*Interviewer),
	}
}

func (im *InterviewerManager) AddInterviewer(name string, email string) uuid.UUID {
	im.mu.Lock()
	defer im.mu.Unlock()
	interviewer := AddInterviewer(name, email)
	im.interviewers[interviewer.id] = interviewer
	return interviewer.id
}