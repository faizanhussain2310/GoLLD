package main

import (
	"sync"
	"github.com/google/uuid"
)

type Candidate struct {
	id   uuid.UUID
	name string
	email string
}

func AddCandidate(name string, email string) *Candidate {
	return &Candidate{
		id: uuid.New(),
		name: name,
		email: email,
	}
}

type CandidateManager struct {
	mu         sync.RWMutex
	candidates map[uuid.UUID]*Candidate
}

func NewCandidateManager() *CandidateManager {
	return &CandidateManager{
		candidates: make(map[uuid.UUID]*Candidate),
	}
}

func (cm *CandidateManager) AddCandidate(name string, email string) uuid.UUID {
	cm.mu.Lock()
	defer cm.mu.Unlock()
	candidate := AddCandidate(name, email)
	cm.candidates[candidate.id] = candidate
	return candidate.id
}