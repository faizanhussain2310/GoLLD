package context_variants

import (
	"context"
	"fmt"
	"time"
)

// =============================================================================
// CONTEXT — ALL VARIANTS EXPLAINED
// =============================================================================
//
// context.Context is an interface with 4 methods:
//
//   type Context interface {
//       Deadline() (deadline time.Time, ok bool)
//       Done() <-chan struct{}
//       Err() error
//       Value(key any) any
//   }
//
// Every function that might block, do IO, or call external services should
// accept a context.Context as its first argument:
//
//   func DoWork(ctx context.Context, ...) error
//
// =============================================================================

// -----------------------------------------------------------------------------
// 1. context.Background()
// -----------------------------------------------------------------------------
// The root context. Never cancelled, no deadline, no values.
// Use this at the top of your program (main, server startup, test setup).
//
// Think of it as the "universe" context — everything derives from it.

func ExampleBackground() {
	ctx := context.Background() // never cancels

	// Pass down to other functions:
	DoWork(ctx)
}

// -----------------------------------------------------------------------------
// 2. context.TODO()
// -----------------------------------------------------------------------------
// Also never cancelled, no deadline, no values.
// Semantically different from Background: signals "I know I need a real context
// here, but haven't wired it up yet."
//
// Use during development as a placeholder. Grep for context.TODO() to find
// places that still need proper context threading.

func ExampleTODO() {
	ctx := context.TODO() // placeholder — replace with real context later
	DoWork(ctx)
}

// -----------------------------------------------------------------------------
// 3. context.WithCancel
// -----------------------------------------------------------------------------
// Creates a child context with a cancel function.
// Calling cancel() closes ctx.Done() and marks ctx.Err() = context.Canceled.
// All descendants of this context are also cancelled.
//
// Use when: you want to stop a goroutine from the outside.
// Rule: ALWAYS defer cancel() to avoid a context leak (goroutine stays alive
//       holding resources even after you're done).

func ExampleWithCancel() {
	parent := context.Background()
	ctx, cancel := context.WithCancel(parent)
	defer cancel() // ALWAYS defer this

	go func() {
		for {
			select {
			case <-ctx.Done():
				fmt.Println("worker stopped:", ctx.Err()) // context.Canceled
				return
			default:
				DoWork(ctx)
			}
		}
	}()

	time.Sleep(100 * time.Millisecond)
	cancel() // signal the goroutine to stop
}

// Cancellation is one-directional (downward only):
//
//   parent ← cancel() does NOT affect parent
//    └── child  ← cancel() closes child.Done()
//         └── grandchild ← also cancelled (descendant)
//
// If parent is cancelled → child and grandchild are also cancelled.
// If child is cancelled → only child and grandchild are affected. Parent is untouched.

// -----------------------------------------------------------------------------
// 4. context.WithTimeout
// -----------------------------------------------------------------------------
// Creates a child context that auto-cancels after a duration.
// Equivalent to: WithDeadline(parent, time.Now().Add(timeout))
//
// Use when: you want an operation to finish within a time limit.
// ctx.Err() will be context.DeadlineExceeded after timeout.
//
// STILL defer cancel() even though timeout auto-cancels — to release resources
// early if the operation completes before the timeout.

func ExampleWithTimeout() {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	err := CallExternalAPI(ctx)
	if err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			fmt.Println("timed out after 2s")
		}
	}
}

// -----------------------------------------------------------------------------
// 5. context.WithDeadline
// -----------------------------------------------------------------------------
// Like WithTimeout, but you specify an absolute time instead of a duration.
//
// Use when: you have an SLA deadline computed from a wall clock.
// e.g., "this entire request must complete by 3:00:00.500"

func ExampleWithDeadline() {
	deadline := time.Now().Add(500 * time.Millisecond)
	ctx, cancel := context.WithDeadline(context.Background(), deadline)
	defer cancel()

	DoWork(ctx)

	// Check if deadline was set:
	if d, ok := ctx.Deadline(); ok {
		fmt.Println("deadline:", d)
	}
}

// WithTimeout vs WithDeadline:
//
//   WithTimeout(ctx, 2*time.Second)                     // 2s from NOW
//   WithDeadline(ctx, time.Now().Add(2*time.Second))    // same thing
//
// Use WithTimeout when you know the duration.
// Use WithDeadline when you propagate a deadline from an incoming request
// (so the sub-call has the remaining budget, not a fresh 2s).

// -----------------------------------------------------------------------------
// 6. context.WithValue
// -----------------------------------------------------------------------------
// Attaches a key-value pair to a context. Any function receiving the context
// can extract the value with ctx.Value(key).
//
// Use for: request-scoped data that should flow through the call stack without
// being passed as explicit function arguments.
//   - request IDs (for logging/tracing)
//   - authenticated user info
//   - trace/span IDs
//
// DO NOT use for: function parameters, optional arguments, configuration.
// If it affects behavior, pass it explicitly.

// Always use a typed key to avoid collisions with other packages.
type contextKey string

const (
	RequestIDKey contextKey = "request_id"
	UserIDKey    contextKey = "user_id"
)

func ExampleWithValue() {
	// Set values (e.g., in HTTP middleware):
	ctx := context.Background()
	ctx = context.WithValue(ctx, RequestIDKey, "abc-123")
	ctx = context.WithValue(ctx, UserIDKey, "user-456")

	// Read values (anywhere down the call stack):
	HandleRequest(ctx)
}

func HandleRequest(ctx context.Context) {
	reqID, _ := ctx.Value(RequestIDKey).(string)
	userID, _ := ctx.Value(UserIDKey).(string)
	fmt.Printf("[%s] handling request for user %s\n", reqID, userID)

	FetchFromDB(ctx) // pass ctx — value flows automatically
}

func FetchFromDB(ctx context.Context) {
	reqID, _ := ctx.Value(RequestIDKey).(string)
	fmt.Printf("[%s] querying DB\n", reqID) // same reqID, no extra argument
}

// WHY typed keys?
// If you use a plain string "request_id", any package can do:
//   ctx.Value("request_id")
// and accidentally collide. With a typed key:
//   type contextKey string
//   const RequestIDKey contextKey = "request_id"
// Only code that imports your package can use RequestIDKey — no collisions.

// =============================================================================
// CONTEXT INHERITANCE TREE
// =============================================================================
//
//   Background()
//    └── WithCancel → can be cancelled explicitly
//         └── WithTimeout → also auto-cancels after duration
//              └── WithValue → carries request_id
//                   └── (passed to goroutines, DB calls, HTTP calls...)
//
// Each child inherits cancellation from its parent.
// Value lookup walks UP the chain:
//   ctx.Value(key) → not found here → check parent → check grandparent → nil

// =============================================================================
// CONTEXT PROPAGATION PATTERN (HTTP SERVER EXAMPLE)
// =============================================================================

func ServeHTTP(ctx context.Context, requestID string) {
	// 1. Attach request-scoped data
	ctx = context.WithValue(ctx, RequestIDKey, requestID)

	// 2. Set a timeout for the whole request
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	// 3. Pass ctx to all downstream calls — they all share the same deadline
	//    and can be cancelled together
	result, err := FetchUser(ctx)
	if err != nil {
		return
	}
	_ = result
}

func FetchUser(ctx context.Context) (string, error) {
	// Respects the deadline set upstream — no need to set its own timeout
	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case <-time.After(100 * time.Millisecond): // simulate DB call
		return "user-data", nil
	}
}

// =============================================================================
// CONTEXT RULES (SUMMARY)
// =============================================================================
//
// 1. ctx is always the FIRST argument: func Foo(ctx context.Context, ...)
// 2. NEVER store ctx in a struct — pass it per-call
// 3. ALWAYS defer cancel() immediately after WithCancel/WithTimeout/WithDeadline
// 4. Use typed keys for WithValue — never plain strings
// 5. Don't use WithValue for function parameters — only request-scoped metadata
// 6. Cancellation flows DOWN: child cancelled → descendants cancelled, parent untouched
// 7. If parent cancelled → all descendants cancelled automatically
// 8. ctx.Err() returns:
//      nil                      — not yet cancelled
//      context.Canceled         — cancel() was called
//      context.DeadlineExceeded — timeout/deadline passed

// =============================================================================
// CHECKING CANCELLATION IN YOUR CODE
// =============================================================================

func WorkerLoop(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			// Context was cancelled or timed out — stop work
			fmt.Println("stopping:", ctx.Err())
			return
		default:
			// Do one unit of work
			DoWork(ctx)
		}
	}
}

// In blocking calls, pass ctx directly:
//   rows, err := db.QueryContext(ctx, query)   // cancels if ctx cancelled
//   resp, err := http.NewRequestWithContext(ctx, "GET", url, nil)

// Stub so the file compiles
func DoWork(_ context.Context)        {}
func CallExternalAPI(_ context.Context) error { return nil }
