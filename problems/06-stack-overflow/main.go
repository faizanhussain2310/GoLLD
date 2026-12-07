package main

import (
	"fmt"
)

func main() {
	fmt.Println("=== Stack Overflow LLD Demo ===")

	// Initialize the system (using interface for clarity)
	var so StackOverflowSystem = NewStackOverflow()

	// Create users
	alice := NewUser("Alice", "alice@example.com")
	bob := NewUser("Bob", "bob@example.com")
	charlie := NewUser("Charlie", "charlie@example.com")

	so.AddUser(alice)
	so.AddUser(bob)
	so.AddUser(charlie)

	fmt.Println("Users created:")
	fmt.Printf("  - %s (%s)\n", alice.name, alice.emailID)
	fmt.Printf("  - %s (%s)\n", bob.name, bob.emailID)
	fmt.Printf("  - %s (%s)\n", charlie.name, charlie.emailID)

	// Create tags via TagManager
	// TagManager is accessed through type assertion since it's not in the interface
	system := so.(*StackOverflow)
	system.tagManager.AddTag("go")
	system.tagManager.AddTag("concurrency")
	system.tagManager.AddTag("design-patterns")
	system.tagManager.AddTag("database")

	fmt.Println("\nTags created: go, concurrency, design-patterns, database")

	// Get tags for questions
	tagGo, _ := system.tagManager.GetTag("go")
	tagConcurrency, _ := system.tagManager.GetTag("concurrency")
	tagPatterns, _ := system.tagManager.GetTag("design-patterns")
	tagDB, _ := system.tagManager.GetTag("database")

	// Question 1: Alice asks about Go concurrency
	q1Tags := map[string]*Tag{"go": tagGo, "concurrency": tagConcurrency}
	q1 := NewQuestion(alice.emailID, "How to use sync.Mutex in Go?",
		WithBody("I am confused about when to use sync.Mutex vs sync.RWMutex in Go. Can someone explain?"),
		WithTags(q1Tags),
	)
	so.PostQuestion(alice, q1)
	fmt.Printf("\nAlice posted question: %s\n", q1.title)

	// Question 2: Bob asks about design patterns
	q2Tags := map[string]*Tag{"design-patterns": tagPatterns}
	q2 := NewQuestion(bob.emailID, "Strategy vs Factory Pattern?",
		WithBody("When should I use Strategy pattern vs Factory pattern? What are the trade-offs?"),
		WithTags(q2Tags),
	)
	so.PostQuestion(bob, q2)
	fmt.Printf("Bob posted question: %s\n", q2.title)

	// Question 3: Alice asks about databases
	q3Tags := map[string]*Tag{"database": tagDB, "go": tagGo}
	q3 := NewQuestion(alice.emailID, "Best Go ORM for PostgreSQL?",
		WithBody("Looking for recommendations on ORMs that work well with PostgreSQL in production."),
		WithTags(q3Tags),
	)
	so.PostQuestion(alice, q3)
	fmt.Printf("Alice posted question: %s\n", q3.title)

	// Bob answers Alice's first question
	a1 := NewAnswer(bob.emailID, "Use sync.Mutex when you have frequent writes. Use sync.RWMutex when reads dominate.")
	so.PostAnswer(bob, q1.id, a1)
	fmt.Printf("\nBob answered Alice's question: '%s'\n", a1.body)

	// Charlie also answers
	a2 := NewAnswer(charlie.emailID, "RWMutex is ~10x faster for read-heavy workloads. Benchmark before deciding.")
	so.PostAnswer(charlie, q1.id, a2)
	fmt.Printf("Charlie answered Alice's question: '%s'\n", a2.body)

	// Comments on questions
	c1 := NewComment("Great question! I had the same confusion.")
	so.PostCommentOnQuestion(charlie, q1.id, c1)
	fmt.Println("\nCharlie commented on Alice's question")

	// Comments on answers
	c2 := NewComment("Thanks for the benchmark tip!")
	so.PostCommentOnAnswer(alice, a2.id, c2)
	fmt.Println("Alice commented on Charlie's answer")

	// Voting on questions via system interface
	fmt.Println("\n--- Voting on Questions ---")
	so.VoteQuestion(bob.emailID, q1.id, true)     // Bob upvotes Alice's Q1 (+5 to Alice)
	so.VoteQuestion(charlie.emailID, q1.id, true) // Charlie upvotes Alice's Q1 (+5 to Alice)
	so.VoteQuestion(alice.emailID, q2.id, true)   // Alice upvotes Bob's Q2 (+5 to Bob)
	fmt.Printf("Q1 vote count: %d (expected: 2)\n", q1.VoteCount())
	fmt.Printf("Q2 vote count: %d (expected: 1)\n", q2.VoteCount())

	fmt.Println("\n--- Voting on Answers ---")
	so.VoteAnswer(alice.emailID, a1.id, true)  // Alice upvotes Bob's A1 (+10 to Bob)
	so.VoteAnswer(alice.emailID, a2.id, true)  // Alice upvotes Charlie's A2 (+10 to Charlie)
	so.VoteAnswer(bob.emailID, a2.id, true)    // Bob upvotes Charlie's A2 (+10 to Charlie)
	fmt.Printf("A1 (Bob's) vote count: %d (expected: 1)\n", a1.voteCount.Load())
	fmt.Printf("A2 (Charlie's) vote count: %d (expected: 2)\n", a2.voteCount.Load())

	// Show reputation (should credit authors, not voters)
	fmt.Println("\n--- Reputation Scores ---")
	fmt.Printf("Alice (questions upvoted: 2): %d (expected: 10)\n", so.GetUserReputation(alice.emailID))
	fmt.Printf("Bob (questions: 1, answers upvoted: 1): %d (expected: 15)\n", so.GetUserReputation(bob.emailID))
	fmt.Printf("Charlie (answers upvoted: 2): %d (expected: 20)\n", so.GetUserReputation(charlie.emailID))

	// Test duplicate vote prevention
	fmt.Println("\n--- Duplicate Vote Prevention ---")
	err := so.VoteQuestion(bob.emailID, q1.id, true) // Bob tries to vote again
	if err != nil {
		fmt.Printf("Bob's duplicate vote on Q1 rejected: %v\n", err)
	}

	// Search questions
	fmt.Println("\n--- Search: Questions tagged 'go' ---")
	goQuestions := so.SearchQuestionsOnTag("go")
	for _, q := range goQuestions {
		fmt.Printf("  - %s\n", q.title)
	}

	fmt.Println("\n--- Search: Questions with 'Pattern' in title/body ---")
	patternQuestions := so.SearchQuestionsOnKeyword("Pattern")
	for _, q := range patternQuestions {
		fmt.Printf("  - %s\n", q.title)
	}

	fmt.Println("\n--- Search: Questions tagged 'database' ---")
	dbQuestions := so.SearchQuestionsOnTag("database")
	for _, q := range dbQuestions {
		fmt.Printf("  - %s\n", q.title)
	}

	// Search user
	fmt.Println("\n--- Search User ---")
	user, err := so.SearchUser("bob@example.com")
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("Found user: %s (%s), reputation: %d\n", user.name, user.emailID, so.GetUserReputation(user.emailID))
	}

	fmt.Println("\n=== Demo Complete ===")
}
