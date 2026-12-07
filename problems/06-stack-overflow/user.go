package main

import (
	"sync"
	"sync/atomic"
)

type User struct {
	name               string
	emailID            string
	reputationStrategy atomic.Int64 // tracks reputation points
	mu                 sync.RWMutex
	questions          map[string]*Question
	answers            map[string]*Answer
}

func NewUser(name, emailID string) *User {
	return &User{
		name:               name,
		emailID:            emailID,
		reputationStrategy: atomic.Int64{},
		questions:          make(map[string]*Question),
		answers:            make(map[string]*Answer),
	}
}

func (u *User) AddQuestion(q *Question) error {
	u.mu.Lock()
	defer u.mu.Unlock()
	if _, ok := u.questions[q.id]; ok {
		return ErrQuestionAlreadyExists
	}
	u.questions[q.id] = q
	return nil
}

func (u *User) AddAnswer(q *Question, a *Answer) error {
	u.mu.Lock()
	defer u.mu.Unlock()
	if _, ok := u.questions[q.id]; ok {
		isAnswerPresent := q.CheckForAnswer(a)
		if isAnswerPresent {
			return ErrAnswerAlreadyExists
		}
		q.AddAnswer(a)
	}
	u.answers[a.id] = a
	return nil
}

func (u *User) AddCommentOnQuestion(q *Question, c *Comment) error {
	u.mu.Lock()
	defer u.mu.Unlock()
	if _, ok := u.questions[q.id]; ok {
		isCommentPresent := q.CheckForComment(c)
		if isCommentPresent {
			return ErrCommentAlreadyExists
		}
		q.AddComment(c)
	}
	return nil
}

func (u *User) AddCommentOnAnswer(a *Answer, c *Comment) error {
	u.mu.Lock()
	defer u.mu.Unlock()
	if _, ok := u.answers[a.id]; ok {
		isCommentPresent := a.CheckForComment(c)
		if isCommentPresent {
			return ErrCommentAlreadyExists
		}
		a.AddComment(c)
	}
	return nil
}
