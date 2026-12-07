package main

import "sync"

type Topic struct {
	Name        string
	subscribers map[string]*Subscriber
	publishers  map[string]*Publisher
}

func NewTopic(name string) *Topic {
	return &Topic{
		Name:        name,
		subscribers: make(map[string]*Subscriber),
		publishers:  make(map[string]*Publisher),
	}
}

func (t *Topic) AddSubscriber(subscriber *Subscriber) error {
	if _, exists := t.subscribers[subscriber.name]; exists {
		return ErrSubscriberForThisTopicAlreadyExists
	}
	t.subscribers[subscriber.name] = subscriber
	return nil
}

func (t *Topic) AddPublisher(publisher *Publisher) error {
	if _, exists := t.publishers[publisher.name]; exists {
		return ErrPublisherForThisTopicAlreadyExists
	}
	t.publishers[publisher.name] = publisher
	return nil
}

func (t *Topic) RemovePublisher(publisher *Publisher) error {
	if _, exists := t.publishers[publisher.name]; !exists {
		return ErrPublisherForThisTopicNotFound
	}
	delete(t.publishers, publisher.name)
	return nil
}

func (t *Topic) RemoveSubscriber(subscriber *Subscriber) error {
	if _, exists := t.subscribers[subscriber.name]; !exists {
		return ErrSubscriberForThisTopicNotFound
	}
	delete(t.subscribers, subscriber.name)
	return nil
}

type TopicManager struct {
	topics map[string]*Topic
	mu     sync.RWMutex
}

func NewTopicManager() *TopicManager {
	return &TopicManager{
		topics: make(map[string]*Topic),
	}
}

func (tm *TopicManager) AddTopic(topicName string) error {
	tm.mu.Lock()
	defer tm.mu.Unlock()
	if _, exists := tm.topics[topicName]; exists {
		return ErrTopicAlreadyExists
	}
	tm.topics[topicName] = NewTopic(topicName)
	return nil
}

func (tm *TopicManager) GetTopic(topicName string) (*Topic, error) {
	tm.mu.RLock()
	defer tm.mu.RUnlock()
	if _, exists := tm.topics[topicName]; !exists {
		return nil, ErrTopicNotFound
	}
	return tm.topics[topicName], nil
}

func (tm *TopicManager) AddSubscriberToTopic(topicName string, subscriber *Subscriber) error {
	tm.mu.Lock()
	defer tm.mu.Unlock()
	if _, exists := tm.topics[topicName]; !exists {
		return ErrTopicNotFound
	}
	return tm.topics[topicName].AddSubscriber(subscriber)
}

func (tm *TopicManager) RemoveSubscriberFromTopic(topicName string, subscriber *Subscriber) error {
	tm.mu.Lock()
	defer tm.mu.Unlock()
	if _, exists := tm.topics[topicName]; !exists {
		return ErrTopicNotFound
	}
	return tm.topics[topicName].RemoveSubscriber(subscriber)
}

func (tm *TopicManager) AddPublisherToTopic(topicName string, publisher *Publisher) error {
	tm.mu.Lock()
	defer tm.mu.Unlock()
	if _, exists := tm.topics[topicName]; !exists {
		return ErrTopicNotFound
	}
	return tm.topics[topicName].AddPublisher(publisher)
}

func (tm *TopicManager) RemovePublisherFromTopic(topicName string, publisher *Publisher) error {
	tm.mu.Lock()
	defer tm.mu.Unlock()
	if _, exists := tm.topics[topicName]; !exists {
		return ErrTopicNotFound
	}
	return tm.topics[topicName].RemovePublisher(publisher)
}

// Worker Pool Pattern
func (tm *TopicManager) Publish(publisherName, topicName, message string) error {
	tm.mu.Lock()
	if _, exists := tm.topics[topicName]; !exists {
		return ErrTopicNotFound
	}
	if _, exists := tm.topics[topicName].publishers[publisherName]; !exists {
		return ErrPublisherNotFound
	}
	jobs := make(chan *Subscriber, len(tm.topics[topicName].subscribers))
	for _, subscriber := range tm.topics[topicName].subscribers {
		jobs <- subscriber
	}
	tm.mu.Unlock()
	close(jobs)

	// Assuming 5 Workers
	var wg sync.WaitGroup
	for range 5 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for subscriber := range jobs {
				subscriber.InsertMessage(CreateMessage(publisherName, message))
			}
		}()
	}
	wg.Wait()
	return nil
}
