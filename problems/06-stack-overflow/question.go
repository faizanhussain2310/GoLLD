package main

import (
	"math/rand"
	"fmt"
	"sync"
	"sync/atomic"
)

type Question struct {
	id string
	authorID string
	title string
	body string
	tags map[string]*Tag
	answers map[string]*Answer
	comments map[string]*Comment
	voteCount atomic.Int64
	voters  map[string]bool // userID -> upvote?
	mu sync.Mutex
}

type Option func(q *Question) 

func NewQuestion(authorID, title string, opts ...Option) *Question {
	q := &Question{
		id: generateQuestionID(),
		authorID: authorID,
		title: title,
		answers: make(map[string]*Answer),
		comments: make(map[string]*Comment),
		voters: make(map[string]bool),
	}
	for _, opt := range opts {
		opt(q)
	}
	return q
}

func WithBody(body string) Option {
	return func(q *Question) {
		q.body = body
	}
}

func WithTags(tags map[string]*Tag) Option {
	return func(q *Question) {
		q.tags = tags
	}
}

func (q *Question) AddAnswer(answer *Answer) error {
	q.mu.Lock()
	defer q.mu.Unlock()

	isAnswerPresent := q.CheckForAnswer(answer)
	if isAnswerPresent {
		return ErrAnswerAlreadyExists
	}

	q.answers[answer.id] = answer
	return nil
}

func (q *Question) AddComment(comment *Comment) error {
	q.mu.Lock()
	defer q.mu.Unlock()

	isCommentPresent := q.CheckForComment(comment)
	if isCommentPresent {
		return ErrCommentAlreadyExists
	}

	q.comments[comment.id] = comment
	return nil
}

func (q *Question) CheckForAnswer(answer *Answer) bool {
	q.mu.Lock()
	defer q.mu.Unlock()

	_, ok := q.answers[answer.id]
	return ok
}

func (q *Question) CheckForComment(comment *Comment) bool {
	q.mu.Lock()
	defer q.mu.Unlock()

	_, ok := q.comments[comment.id]
	return ok
}

func (q *Question) Vote(userID string) bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	if _, ok := q.voters[userID]; ok {
		return false // already voted
	}
	q.voters[userID] = true
	q.voteCount.Add(1)
	return true
}

func (q *Question) UndoVote(userID string) bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	if _, ok := q.voters[userID]; !ok {
		return false // didn't vote
	}
	delete(q.voters, userID)
	q.voteCount.Add(-1)
	return true
}

func (q *Question) VoteCount() int64 {
	return q.voteCount.Load()
}

func generateQuestionID() string {
	return fmt.Sprintf("Question-%d", rand.Intn(1000000))
}
