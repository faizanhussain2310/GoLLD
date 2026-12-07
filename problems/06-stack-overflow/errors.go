package main

import "errors"

var (
	ErrQuestionNotFound          = errors.New("question not found")
	ErrAnswerNotFound            = errors.New("answer not found")
	ErrCommentNotFound           = errors.New("comment not found")
	ErrQuestionAlreadyExists     = errors.New("question already exists")
	ErrAnswerAlreadyExists       = errors.New("answer already exists")
	ErrCommentAlreadyExists      = errors.New("comment already exists")
	ErrTagAlreadyExists          = errors.New("tag already exists")
	ErrTagNotFound               = errors.New("tag not found")
	ErrUserNotFound              = errors.New("user not found")
	ErrAlreadyVoted              = errors.New("user already voted")
	ErrNotVoted                  = errors.New("user has not voted")
)