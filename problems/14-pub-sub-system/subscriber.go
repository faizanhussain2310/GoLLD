package main

import "sync"

type Message struct {
	publisherName string
	message       string
}

func CreateMessage(publisherName, message string) *Message {
	return &Message{publisherName: publisherName, message: message}
}

type Subscriber struct {
	name string
	messages chan *Message
}

func NewSubscriber(name string) *Subscriber {
	return &Subscriber{name: name, messages: make(chan *Message, 10)}
}

func (s *Subscriber) InsertMessage(message *Message) {
	select {
	case s.messages <- message:
	default:
	}
}

func (s *Subscriber) GetMessages() <-chan *Message {
	return s.messages
}

type SubscriberManager struct {
	subscribers map[string]*Subscriber
	mu sync.RWMutex
}

func NewSubscriberManager() *SubscriberManager {
	return &SubscriberManager{
		subscribers: make(map[string]*Subscriber),
	}
}

func (sm *SubscriberManager) CreateSubscriber(name string) error {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	if _, exists := sm.subscribers[name]; exists {
		return ErrSubscriberAlreadyExists
	}
	subscriber := NewSubscriber(name)
	sm.subscribers[name] = subscriber
	return nil
}

func (sm *SubscriberManager) GetSubscriber(name string) (*Subscriber, error) {
	sm.mu.RLock()
	defer sm.mu.RUnlock()
	if subscriber, exists := sm.subscribers[name]; exists {
		return subscriber, nil
	}
	return nil, ErrSubscriberNotFound
}

func (sm *SubscriberManager) GetMessage(subscriberName string) (<-chan *Message, error) {
	sm.mu.RLock()
	defer sm.mu.RUnlock()
	if subscriber, exists := sm.subscribers[subscriberName]; exists {
		return subscriber.GetMessages(), nil
	}
	return nil, ErrSubscriberNotFound
}
