package main

import (
	"sync/atomic"
	"fmt"
	"math/rand"
	"sync"
)

type Answer struct {
	id      string
	authorID string
	body    string
	voteCount atomic.Int64
	voters   map[string]bool // userID -> upvote?
	comments map[string]*Comment
	mu       sync.Mutex
}

type AnswerOption func(a *Answer) 

func NewAnswer(authorID, body string, opts ...AnswerOption) *Answer {
	a := &Answer{
		id:      generateAnswerID(),
		authorID: authorID,
		body:    body,
		voters:  make(map[string]bool),
		comments: make(map[string]*Comment),
	}
	for _, opt := range opts {
		opt(a)
	}
	return a
}

func WithComment(comment *Comment) AnswerOption {
	return func(a *Answer) {
		a.comments[comment.id] = comment
	}
}

func (a *Answer) AddComment(comment *Comment) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.comments[comment.id] = comment
}

func (a *Answer) CheckForComment(comment *Comment) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	_, ok := a.comments[comment.id]
	return ok
}

func (a *Answer) Vote(userID string) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	if _, ok := a.voters[userID]; ok {
		return false // already voted
	}
	a.voters[userID] = true
	a.voteCount.Add(1)
	return true
}

func (a *Answer) UndoVote(userID string) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	if _, ok := a.voters[userID]; !ok {
		return false // didn't vote
	}
	delete(a.voters, userID)
	a.voteCount.Add(-1)
	return true
}

func generateAnswerID() string {
	return fmt.Sprintf("Answer-%d", rand.Intn(1000000))
}