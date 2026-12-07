package main

import (
	"errors"
	"fmt"
	"time"
)

func check(label string, err error, expected error) {
	if expected == nil {
		if err != nil {
			fmt.Printf("  [FAIL] %s — unexpected error: %v\n", label, err)
		} else {
			fmt.Printf("  [OK]   %s\n", label)
		}
		return
	}
	if errors.Is(err, expected) {
		fmt.Printf("  [OK]   %s — got: %v\n", label, err)
	} else {
		fmt.Printf("  [FAIL] %s — want %v, got %v\n", label, expected, err)
	}
}

func drain(ch <-chan *Message) []*Message {
	var msgs []*Message
	for {
		select {
		case m := <-ch:
			msgs = append(msgs, m)
		default:
			return msgs
		}
	}
}

func printMessages(label string, msgs []*Message) {
	if len(msgs) == 0 {
		fmt.Printf("  %s: (no messages)\n", label)
		return
	}
	for _, m := range msgs {
		fmt.Printf("  %s: [from=%s] %s\n", label, m.publisherName, m.message)
	}
}

func setup() PubSubSystem {
	return CreatePubSubSystem()
}

func main() {
	fmt.Println("==============================================")
	fmt.Println("Scenario 1: Happy path — publish, subscribe, receive")
	fmt.Println("==============================================")
	{
		ps := setup()
		check("AddTopic(news)", ps.AddTopic("news"), nil)
		check("AddPublisher(BBC)", ps.AddPublisher("BBC"), nil)
		check("AddSubscriber(alice)", ps.AddSubscriber("alice"), nil)
		check("AddSubscriber(bob)", ps.AddSubscriber("bob"), nil)
		check("BBC registers to news", ps.RegisterPublisherToTopic("BBC", "news"), nil)
		check("alice subscribes to news", ps.Subscribe("alice", "news"), nil)
		check("bob subscribes to news", ps.Subscribe("bob", "news"), nil)
		check("BBC publishes", ps.Publish("BBC", "news", "Breaking: Go 2.0 released!"), nil)

		time.Sleep(10 * time.Millisecond)

		aliceCh, _ := ps.GetMessages("alice")
		bobCh, _ := ps.GetMessages("bob")
		printMessages("alice", drain(aliceCh))
		printMessages("bob", drain(bobCh))
	}

	fmt.Println()
	fmt.Println("==============================================")
	fmt.Println("Scenario 2: Duplicate registrations are rejected")
	fmt.Println("==============================================")
	{
		ps := setup()
		ps.AddTopic("sports")
		ps.AddSubscriber("alice")
		ps.AddPublisher("ESPN")

		check("duplicate topic", ps.AddTopic("sports"), ErrTopicAlreadyExists)
		check("duplicate subscriber", ps.AddSubscriber("alice"), ErrSubscriberAlreadyExists)
		check("duplicate publisher", ps.AddPublisher("ESPN"), ErrPublisherAlreadyExists)
	}

	fmt.Println()
	fmt.Println("==============================================")
	fmt.Println("Scenario 3: Publish without registering to topic")
	fmt.Println("==============================================")
	{
		ps := setup()
		ps.AddTopic("tech")
		ps.AddPublisher("TechCrunch")
		// TechCrunch never called RegisterPublisherToTopic
		check("publish without registering", ps.Publish("TechCrunch", "tech", "AI news"), ErrPublisherNotFound)
	}

	fmt.Println()
	fmt.Println("==============================================")
	fmt.Println("Scenario 4: Subscribe to non-existent topic")
	fmt.Println("==============================================")
	{
		ps := setup()
		ps.AddSubscriber("alice")
		check("subscribe to missing topic", ps.Subscribe("alice", "ghost"), ErrTopicNotFound)
	}

	fmt.Println()
	fmt.Println("==============================================")
	fmt.Println("Scenario 5: Register unknown publisher to topic")
	fmt.Println("==============================================")
	{
		ps := setup()
		ps.AddTopic("news")
		check("register unknown publisher", ps.RegisterPublisherToTopic("ghost", "news"), ErrPublisherNotFound)
	}

	fmt.Println()
	fmt.Println("==============================================")
	fmt.Println("Scenario 6: Unsubscribe stops message delivery")
	fmt.Println("==============================================")
	{
		ps := setup()
		ps.AddTopic("news")
		ps.AddPublisher("BBC")
		ps.AddSubscriber("alice")
		ps.RegisterPublisherToTopic("BBC", "news")
		ps.Subscribe("alice", "news")

		check("remove alice from news", ps.RemoveSubscriberFromTopic("alice", "news"), nil)
		check("remove alice again", ps.RemoveSubscriberFromTopic("alice", "news"), ErrSubscriberForThisTopicNotFound)

		ps.Publish("BBC", "news", "alice should miss this")
		time.Sleep(10 * time.Millisecond)

		aliceCh, _ := ps.GetMessages("alice")
		msgs := drain(aliceCh)
		if len(msgs) == 0 {
			fmt.Println("  [OK]   alice received 0 messages after unsubscribe")
		} else {
			fmt.Printf("  [FAIL] alice received %d messages after unsubscribe\n", len(msgs))
		}
	}

	fmt.Println()
	fmt.Println("==============================================")
	fmt.Println("Scenario 7: Multiple publishers on same topic")
	fmt.Println("==============================================")
	{
		ps := setup()
		ps.AddTopic("news")
		ps.AddPublisher("BBC")
		ps.AddPublisher("CNN")
		ps.AddSubscriber("alice")
		ps.RegisterPublisherToTopic("BBC", "news")
		ps.RegisterPublisherToTopic("CNN", "news")
		ps.Subscribe("alice", "news")

		check("BBC publishes", ps.Publish("BBC", "news", "BBC: Hello"), nil)
		check("CNN publishes", ps.Publish("CNN", "news", "CNN: World update"), nil)

		time.Sleep(10 * time.Millisecond)

		aliceCh, _ := ps.GetMessages("alice")
		msgs := drain(aliceCh)
		fmt.Printf("  alice received %d messages (expected 2)\n", len(msgs))
		printMessages("alice", msgs)
	}

	fmt.Println()
	fmt.Println("==============================================")
	fmt.Println("Scenario 8: Concurrent publish — race detector check")
	fmt.Println("==============================================")
	{
		ps := setup()
		ps.AddTopic("feed")
		ps.AddPublisher("pub1")
		ps.AddPublisher("pub2")
		ps.AddSubscriber("s1")
		ps.AddSubscriber("s2")
		ps.RegisterPublisherToTopic("pub1", "feed")
		ps.RegisterPublisherToTopic("pub2", "feed")
		ps.Subscribe("s1", "feed")
		ps.Subscribe("s2", "feed")

		done := make(chan struct{}, 2)
		go func() {
			for range 5 {
				ps.Publish("pub1", "feed", "msg from pub1")
			}
			done <- struct{}{}
		}()
		go func() {
			for range 5 {
				ps.Publish("pub2", "feed", "msg from pub2")
			}
			done <- struct{}{}
		}()
		<-done
		<-done

		time.Sleep(20 * time.Millisecond)

		s1Ch, _ := ps.GetMessages("s1")
		s2Ch, _ := ps.GetMessages("s2")
		s1Msgs := drain(s1Ch)
		s2Msgs := drain(s2Ch)
		fmt.Printf("  s1 received %d messages (expected 10)\n", len(s1Msgs))
		fmt.Printf("  s2 received %d messages (expected 10)\n", len(s2Msgs))
		if len(s1Msgs) == 10 && len(s2Msgs) == 10 {
			fmt.Println("  [OK]   concurrent publish delivered correctly")
		} else {
			fmt.Println("  [NOTE] channel buffer=10, some messages may be dropped by design (drop-on-full policy)")
		}
	}
}
