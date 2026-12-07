package main

import (
	"strings"
	"sync"
)

// StackOverflowSystem defines the public interface.
// Extracted for testability and to show API design thinking.
type StackOverflowSystem interface {
	AddUser(user *User)
	PostQuestion(user *User, question *Question)
	PostAnswer(user *User, questionID string, answer *Answer) error
	PostCommentOnQuestion(user *User, questionID string, comment *Comment) error
	PostCommentOnAnswer(user *User, answerID string, comment *Comment) error
	VoteQuestion(userID string, questionID string, up bool) error
	VoteAnswer(userID string, answerID string, up bool) error
	SearchQuestionsOnKeyword(keyword string) []*Question
	SearchQuestionsOnTag(tag string) []*Question
	GetUserReputation(emailID string) int64
	SearchUser(emailID string) (*User, error)
}

// Compile-time check: StackOverflow implements StackOverflowSystem
var _ StackOverflowSystem = (*StackOverflow)(nil)

type StackOverflow struct {
	users      map[string]*User
	questions  map[string]*Question
	answers    map[string]*Answer
	tagManager *TagManager
	mu         sync.RWMutex
}

func NewStackOverflow() *StackOverflow {
	return &StackOverflow{
		users:      make(map[string]*User),
		questions:  make(map[string]*Question),
		answers:    make(map[string]*Answer),
		tagManager: NewTagManager(),
	}
}

func (so *StackOverflow) AddUser(user *User) {
	so.mu.Lock()
	defer so.mu.Unlock()
	so.users[user.emailID] = user
}

func (so *StackOverflow) PostQuestion(user *User, question *Question) {
	so.mu.Lock()
	defer so.mu.Unlock()
	so.questions[question.id] = question
	so.users[user.emailID].AddQuestion(question)
}

func (so *StackOverflow) PostAnswer(user *User, questionID string, answer *Answer) error {
	so.mu.Lock()
	defer so.mu.Unlock()
	question, ok := so.questions[questionID]
	if !ok {
		return ErrQuestionNotFound
	}
	so.answers[answer.id] = answer
	err := so.users[user.emailID].AddAnswer(question, answer)
	if err != nil {
		return err
	}
	return nil
}

func (so *StackOverflow) PostCommentOnQuestion(user *User, questionID string, comment *Comment) error {
	so.mu.Lock()
	defer so.mu.Unlock()
	question, ok := so.questions[questionID]
	if !ok {
		return ErrQuestionNotFound
	}
	err := so.users[user.emailID].AddCommentOnQuestion(question, comment)
	if err != nil {
		return err
	}
	return nil
}

func (so *StackOverflow) PostCommentOnAnswer(user *User, answerID string, comment *Comment) error {
	so.mu.Lock()
	defer so.mu.Unlock()
	answer, ok := so.answers[answerID]
	if !ok {
		return ErrAnswerNotFound
	}
	err := so.users[user.emailID].AddCommentOnAnswer(answer, comment)
	if err != nil {
		return err
	}
	return nil
}

// VoteQuestion credits reputation to the question author.
// Prevents duplicate votes by the same user.
func (so *StackOverflow) VoteQuestion(userID string, questionID string, up bool) error {
	so.mu.Lock()
	defer so.mu.Unlock()

	question, ok := so.questions[questionID]
	if !ok {
		return ErrQuestionNotFound
	}

	author, ok := so.users[question.authorID]
	if !ok {
		return ErrUserNotFound
	}

	if up {
		if !question.Vote(userID) {
			return ErrAlreadyVoted
		}
		author.reputationStrategy.Add(5)
	} else {
		if !question.UndoVote(userID) {
			return ErrNotVoted
		}
		author.reputationStrategy.Add(-2)
	}
	return nil
}

// VoteAnswer credits reputation to the answer author.
// Prevents duplicate votes by the same user.
func (so *StackOverflow) VoteAnswer(userID string, answerID string, up bool) error {
	so.mu.Lock()
	defer so.mu.Unlock()

	answer, ok := so.answers[answerID]
	if !ok {
		return ErrAnswerNotFound
	}

	author, ok := so.users[answer.authorID]
	if !ok {
		return ErrUserNotFound
	}

	if up {
		if !answer.Vote(userID) {
			return ErrAlreadyVoted
		}
		author.reputationStrategy.Add(10)
	} else {
		if !answer.UndoVote(userID) {
			return ErrNotVoted
		}
		author.reputationStrategy.Add(-2)
	}
	return nil
}

func (so *StackOverflow) SearchQuestionsOnKeyword(keyword string) []*Question {
	so.mu.RLock()
	defer so.mu.RUnlock()
	result := make([]*Question, 0, len(so.questions))

	for _, question := range so.questions {
		question.mu.Lock()
		if strings.Contains(question.title, keyword) || strings.Contains(question.body, keyword) {
			result = append(result, question)
		}
		question.mu.Unlock()
	}
	return result
}

func (so *StackOverflow) SearchQuestionsOnTag(tag string) []*Question {
	so.mu.RLock()
	defer so.mu.RUnlock()
	result := make([]*Question, 0, len(so.questions))

	for _, question := range so.questions {
		question.mu.Lock()
		if question.tags != nil {
			if _, ok := question.tags[tag]; ok {
				result = append(result, question)
			}
		}
		question.mu.Unlock()
	}
	return result
}

func (so *StackOverflow) GetUserReputation(emailID string) int64 {
	so.mu.RLock()
	user, ok := so.users[emailID]
	so.mu.RUnlock()
	if !ok {
		return 0
	}
	return user.reputationStrategy.Load()
}

func (so *StackOverflow) SearchUser(emailID string) (*User, error) {
	so.mu.RLock()
	user, ok := so.users[emailID]
	so.mu.RUnlock()
	if ok {
		return user, nil
	}
	return nil, ErrUserNotFound
}
