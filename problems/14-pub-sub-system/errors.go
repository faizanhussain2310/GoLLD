package main

import "errors"

var (
	ErrPublisherNotFound = errors.New("publisher not found")
	ErrSubscriberNotFound = errors.New("subscriber not found")
	ErrTopicNotFound = errors.New("topic not found")
	ErrPublisherAlreadyExists = errors.New("publisher already exists")
	ErrSubscriberAlreadyExists = errors.New("subscriber already exists")
	ErrSubscriberForThisTopicAlreadyExists = errors.New("subscriber already exists for this topic")
	ErrPublisherForThisTopicAlreadyExists = errors.New("publisher already exists for this topic")
	ErrPublisherForThisTopicNotFound = errors.New("publisher not found for this topic")
	ErrSubscriberForThisTopicNotFound = errors.New("subscriber not found for this topic")	
	ErrTopicAlreadyExists = errors.New("topic already exists")
)
