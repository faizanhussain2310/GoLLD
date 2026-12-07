Functional Requirements
- The Pub-Sub system should allow publishers to publish messages to specific topics.
- Subscribers should be able to subscribe to topics of interest and receive messages published to those topics.
- The system should support multiple publishers and subscribers.
- Messages should be delivered to all subscribers of a topic in real-time.
- The system should handle concurrent access and ensure thread safety.
- The Pub-Sub system should be scalable and efficient in terms of message delivery.


Phase 1
Clarifications: 
- Assuming that we are allowed to use inbuilt facilities of Go i.e., channels
- Assuming channels to be buffered with a capacity of 10 by default (user-configurable)
- Assuming we can go with worker-pool pattern for message sending to subscribers
- Assuming if the subscriber's message channel is full, the message is dropped


Phase 2
Entities:
- Subscriber(SubscriberName)
- Topic(TopicName, List<SubscriberId>, List<PublisherId>)
- Publisher(PublisherName, PublisherId)
- TopicManager(map[TopicName]Topic)
- SubscriberManager(map[SubscriberName]Subscriber)
- PublisherManager(map[PublisherName]Publisher)
- PubSubSystem(TopicManager, SubscriberManager, PublisherManager)


Phase 3
Relationships:
- TopicManager manages Topic entities
- SubscriberManager manages Subscriber entities
- PublisherManager manages Publisher entities


Phase 4
Core Data Structures:
- map for storing topics, subscribers, and publishers
- go's built-in channels for message passing
- worker-pool for message sending


Phase 5
Public API:
- AddTopic(TopicName) error
- AddSubscriber(SubscriberName) error
- AddPublisher(PublisherName) error
- RegisterPublisherToTopic(PublisherName, TopicName string) error
- RemoveSubscriberFromTopic(SubscriberName, topicName) error
- RemovePublisherFromTopic(PublisherName, topicName) error
- Subscribe(SubscriberName, TopicName) error
- Publish(PublisherName, TopicName, Message) error
- GetMessages(SubscriberName) <-chan Message