package main

import "errors"

var (
	ErrTaskNotFound           = errors.New("task not found")
	ErrTaskAlreadyExists      = errors.New("task already exists")
	ErrInvalidTaskId          = errors.New("invalid task id")
	ErrInvalidMoveOfTaskState = errors.New("invalid move of task state")
	ErrInvalidTaskStatus      = errors.New("invalid task status")
)
