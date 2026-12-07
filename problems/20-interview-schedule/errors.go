package main

import "errors"

var (
	ErrInterviewerNotFound = errors.New("interviewer not found")
	ErrInterviewerAlreadyExists = errors.New("interviewer already exists")
	ErrInterviewerNotAvailable = errors.New("interviewer not available")
	ErrInterviewerNotScheduled = errors.New("interviewer not scheduled")
	ErrAvailabilityNotFound = errors.New("availability not found")
	ErrInvalidDate = errors.New("invalid date, expected format 2006-01-02")
	ErrInvalidTime = errors.New("invalid time, expected format 15:04")
	ErrInvalidTimeRange = errors.New("end time must be after start time")
)