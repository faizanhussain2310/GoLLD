package main

import "sync"

type PubSubSystem interface {
	AddTopic(TopicName string) error
	AddSubscriber(SubscriberName string) error
	AddPublisher(PublisherName string) error
	Subscribe(SubscriberName, TopicName string) error
	RegisterPublisherToTopic(PublisherName, TopicName string) error
	Publish(PublisherName, TopicName, Message string) error
	RemoveSubscriberFromTopic(SubscriberName, topicName string) error
	RemovePublisherFromTopic(PublisherName, topicName string) error
	GetMessages(SubscriberName string) (<-chan *Message, error)
}

var _ PubSubSystem = (*PubSubSystemImpl)(nil)

type PubSubSystemImpl struct {
	topicManager      *TopicManager
	subscriberManager *SubscriberManager
	publisherManager  *PublisherManager
}

func CreatePubSubSystem() *PubSubSystemImpl {
	return &PubSubSystemImpl{
		topicManager:      NewTopicManager(),
		subscriberManager: NewSubscriberManager(),
		publisherManager:  NewPublisherManager(),
	}
}

func (p *PubSubSystemImpl) AddTopic(TopicName string) error {
	return p.topicManager.AddTopic(TopicName)
}

func (p *PubSubSystemImpl) AddSubscriber(SubscriberName string) error {
	return p.subscriberManager.CreateSubscriber(SubscriberName)
}

func (p *PubSubSystemImpl) AddPublisher(PublisherName string) error {
	return p.publisherManager.CreatePublisher(PublisherName)
}

func (p *PubSubSystemImpl) Subscribe(SubscriberName, TopicName string) error {
	subscriber, err := p.subscriberManager.GetSubscriber(SubscriberName)
	if err != nil {
		return err
	}
	return p.topicManager.AddSubscriberToTopic(TopicName, subscriber)
}

func (p *PubSubSystemImpl) RegisterPublisherToTopic(PublisherName, TopicName string) error {
	publisher, err := p.publisherManager.GetPublisher(PublisherName)
	if err != nil {
		return err
	}
	return p.topicManager.AddPublisherToTopic(TopicName, publisher)
}

func (p *PubSubSystemImpl) Publish(PublisherName, TopicName, Message string) error {
	return p.topicManager.Publish(PublisherName, TopicName, Message)
}

func (p *PubSubSystemImpl) RemoveSubscriberFromTopic(SubscriberName, TopicName string) error {
	subscriber, err := p.subscriberManager.GetSubscriber(SubscriberName)
	if err != nil {
		return err
	}
	return p.topicManager.RemoveSubscriberFromTopic(TopicName, subscriber)
}

func (p *PubSubSystemImpl) RemovePublisherFromTopic(PublisherName, TopicName string) error {
	publisher, err := p.publisherManager.GetPublisher(PublisherName)
	if err != nil {
		return err
	}
	return p.topicManager.RemovePublisherFromTopic(TopicName, publisher)
}

func (p *PubSubSystemImpl) GetMessages(SubscriberName string) (<-chan *Message, error) {
	subscriber, err := p.subscriberManager.GetSubscriber(SubscriberName)
	if err != nil {
		return nil, err
	}
	return subscriber.GetMessages(), nil
}

// drainMessages collects all currently buffered messages from a channel
// without blocking. Used only in tests/demo.
func drainMessages(ch <-chan *Message) []*Message {
	var wg sync.WaitGroup
	results := make(chan *Message, 100)
	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			select {
			case m := <-ch:
				results <- m
			default:
				return
			}
		}
	}()
	wg.Wait()
	close(results)
	var msgs []*Message
	for m := range results {
		msgs = append(msgs, m)
	}
	return msgs
}
