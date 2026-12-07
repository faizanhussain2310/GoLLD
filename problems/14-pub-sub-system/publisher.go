package main

import "sync"

type Publisher struct {
	name string
}

func NewPublisher(name string) *Publisher {
	return &Publisher{
		name: name,
	}
}

type PublisherManager struct {
	publishers map[string]*Publisher
	mu         sync.RWMutex
}

func NewPublisherManager() *PublisherManager {
	return &PublisherManager{
		publishers: make(map[string]*Publisher),
	}
}

func (pm *PublisherManager) CreatePublisher(name string) error {
	pm.mu.Lock()
	defer pm.mu.Unlock()
	if _, exists := pm.publishers[name]; exists {
		return ErrPublisherAlreadyExists
	}
	pm.publishers[name] = NewPublisher(name)
	return nil
}

func (pm *PublisherManager) GetPublisher(name string) (*Publisher, error) {
	pm.mu.RLock()
	defer pm.mu.RUnlock()
	if publisher, exists := pm.publishers[name]; exists {
		return publisher, nil
	}
	return nil, ErrPublisherNotFound
}
