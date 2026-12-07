// =============================================================================
// BEHAVIORAL PATTERN 3: COMMAND
// BEHAVIORAL PATTERN 4: CHAIN OF RESPONSIBILITY (Middleware)
// =============================================================================
//
// COMMAND:
//   Classic: Encapsulate a request as an object, allowing parameterization,
//   queuing, logging, and undo/redo.
//
//   Go adaptation: A Command is naturally expressed as a function (or a
//   struct implementing Execute() if it needs state/undo). The function-type
//   approach removes most of the GoF boilerplate.
//
// CHAIN OF RESPONSIBILITY:
//   Classic: Pass a request along a chain of handlers until one handles it.
//
//   Go adaptation: This IS HTTP middleware in Go. Each middleware wraps the
//   next handler. The chain is built by composing handler wrappers.
//
// =============================================================================

package behavioral

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"
)

// =============================================================================
// COMMAND PATTERN
// =============================================================================

// ─────────────────────────────────────────────────────────────────────────────
// A: Function-type Command (simple — no undo needed)
// ─────────────────────────────────────────────────────────────────────────────

type Command func() error

// CommandQueue buffers and executes commands. This is also a Worker Pool lite.
type CommandQueue struct {
	commands []Command
}

func (q *CommandQueue) Enqueue(cmd Command) {
	q.commands = append(q.commands, cmd)
}

func (q *CommandQueue) ExecuteAll() []error {
	var errs []error
	for _, cmd := range q.commands {
		if err := cmd(); err != nil {
			errs = append(errs, err)
		}
	}
	q.commands = q.commands[:0]
	return errs
}

// ─────────────────────────────────────────────────────────────────────────────
// B: Struct Command with Undo support (full GoF)
// ─────────────────────────────────────────────────────────────────────────────

type UndoableCommand interface {
	Execute() error
	Undo() error
	Description() string
}

// Concrete commands for a text editor

type TextDocument struct {
	content strings.Builder
}

func (d *TextDocument) String() string { return d.content.String() }

type AppendTextCommand struct {
	doc  *TextDocument
	text string
}

func (c *AppendTextCommand) Execute() error {
	c.doc.content.WriteString(c.text)
	return nil
}

func (c *AppendTextCommand) Undo() error {
	current := c.doc.content.String()
	if !strings.HasSuffix(current, c.text) {
		return fmt.Errorf("undo: text %q not at end", c.text)
	}
	newContent := current[:len(current)-len(c.text)]
	c.doc.content.Reset()
	c.doc.content.WriteString(newContent)
	return nil
}

func (c *AppendTextCommand) Description() string {
	return fmt.Sprintf("AppendText(%q)", c.text)
}

type DeleteLastNCommand struct {
	doc     *TextDocument
	n       int
	deleted string // saved for undo
}

func (c *DeleteLastNCommand) Execute() error {
	s := c.doc.content.String()
	if len(s) < c.n {
		return fmt.Errorf("not enough characters to delete")
	}
	c.deleted = s[len(s)-c.n:]
	newContent := s[:len(s)-c.n]
	c.doc.content.Reset()
	c.doc.content.WriteString(newContent)
	return nil
}

func (c *DeleteLastNCommand) Undo() error {
	c.doc.content.WriteString(c.deleted)
	return nil
}

func (c *DeleteLastNCommand) Description() string {
	return fmt.Sprintf("DeleteLast(%d)", c.n)
}

// CommandHistory manages execute/undo stack
type CommandHistory struct {
	done []UndoableCommand
}

func (h *CommandHistory) Execute(cmd UndoableCommand) error {
	if err := cmd.Execute(); err != nil {
		return err
	}
	h.done = append(h.done, cmd)
	return nil
}

func (h *CommandHistory) Undo() error {
	n := len(h.done)
	if n == 0 {
		return errors.New("nothing to undo")
	}
	cmd := h.done[n-1]
	h.done = h.done[:n-1]
	fmt.Printf("UNDO: %s\n", cmd.Description())
	return cmd.Undo()
}

func CommandDemo() {
	// Function-type command queue
	q := &CommandQueue{}
	q.Enqueue(func() error { fmt.Println("CMD: create directory"); return nil })
	q.Enqueue(func() error { fmt.Println("CMD: write config"); return nil })
	q.Enqueue(func() error { return fmt.Errorf("CMD: connect to DB failed") })
	q.Enqueue(func() error { fmt.Println("CMD: start server"); return nil })
	errs := q.ExecuteAll()
	fmt.Printf("command queue: %d errors\n", len(errs))

	// Struct command with undo
	doc := &TextDocument{}
	history := &CommandHistory{}

	_ = history.Execute(&AppendTextCommand{doc: doc, text: "Hello"})
	_ = history.Execute(&AppendTextCommand{doc: doc, text: ", World"})
	_ = history.Execute(&AppendTextCommand{doc: doc, text: "!"})
	fmt.Println("doc:", doc.String()) // Hello, World!

	_ = history.Undo()                           // removes "!"
	fmt.Println("doc after undo:", doc.String()) // Hello, World

	_ = history.Execute(&DeleteLastNCommand{doc: doc, n: 6})
	fmt.Println("doc after delete:", doc.String()) // Hello

	_ = history.Undo()                                  // restore ", World"
	fmt.Println("doc after undo delete:", doc.String()) // Hello, World
}

// =============================================================================
// CHAIN OF RESPONSIBILITY — MIDDLEWARE PATTERN
// =============================================================================
// This is THE dominant Go pattern. HTTP middleware is Chain of Responsibility.
// Each middleware wraps the next — the request passes down the chain.

// ─────────────────────────────────────────────────────────────────────────────
// Custom middleware chain (not using net/http for clarity)
// ─────────────────────────────────────────────────────────────────────────────

type Request struct {
	Method  string
	Path    string
	Headers map[string]string
	Body    string
	UserID  string // set by auth middleware
}

type Response struct {
	Status int
	Body   string
}

// Handler is the core function type
type Handler2 func(ctx context.Context, req Request) Response

// Middleware wraps a Handler — each one is a link in the chain
type Middleware func(next Handler2) Handler2

// ─── Concrete Middlewares ────────────────────────────────────────────────────

// LoggingMiddleware logs every request/response
func LoggingMiddleware(next Handler2) Handler2 {
	return func(ctx context.Context, req Request) Response {
		start := time.Now()
		fmt.Printf("→ %s %s\n", req.Method, req.Path)
		resp := next(ctx, req)
		fmt.Printf("← %s %s %d (%v)\n", req.Method, req.Path, resp.Status, time.Since(start))
		return resp
	}
}

// RecoveryMiddleware catches panics and returns 500
func RecoveryMiddleware(next Handler2) Handler2 {
	return func(ctx context.Context, req Request) Response {
		defer func() {
			if r := recover(); r != nil {
				fmt.Printf("PANIC recovered: %v\n", r)
			}
		}()
		return next(ctx, req)
	}
}

// AuthMiddleware validates API key and sets UserID
func AuthMiddleware(validKeys map[string]string) Middleware {
	return func(next Handler2) Handler2 {
		return func(ctx context.Context, req Request) Response {
			apiKey := req.Headers["X-API-Key"]
			userID, ok := validKeys[apiKey]
			if !ok {
				return Response{Status: 401, Body: "unauthorized"}
			}
			req.UserID = userID
			return next(ctx, req)
		}
	}
}

// RateLimitMiddleware allows N requests per caller (simplified, no window)
func RateLimitMiddleware(maxCalls int) Middleware {
	counts := make(map[string]int)
	var mu sync.Mutex
	return func(next Handler2) Handler2 {
		return func(ctx context.Context, req Request) Response {
			mu.Lock()
			counts[req.UserID]++
			count := counts[req.UserID]
			mu.Unlock()
			if count > maxCalls {
				return Response{Status: 429, Body: "rate limit exceeded"}
			}
			return next(ctx, req)
		}
	}
}

// Chain builds the middleware chain. Order: first middleware = outermost = runs first.
func Chain(h Handler2, middlewares ...Middleware) Handler2 {
	// Apply in reverse so the first middleware in the list wraps outermost
	for i := len(middlewares) - 1; i >= 0; i-- {
		h = middlewares[i](h)
	}
	return h
}

// ─── Handler ─────────────────────────────────────────────────────────────────

func UserHandler(ctx context.Context, req Request) Response {
	if req.Path == "/panic" {
		panic("intentional panic for demo")
	}
	return Response{
		Status: 200,
		Body:   fmt.Sprintf("Hello, %s! You accessed %s", req.UserID, req.Path),
	}
}

func ChainDemo() {
	validKeys := map[string]string{
		"key-alice": "alice",
		"key-bob":   "bob",
	}

	handler := Chain(
		UserHandler,
		RecoveryMiddleware,        // outermost: catches panics from everything below
		LoggingMiddleware,         // logs after recovery — sees all requests
		AuthMiddleware(validKeys), // validates auth before rate limit
		RateLimitMiddleware(3),    // innermost before handler
	)

	ctx := context.Background()

	// Valid request
	resp := handler(ctx, Request{
		Method:  "GET",
		Path:    "/users/me",
		Headers: map[string]string{"X-API-Key": "key-alice"},
	})
	fmt.Printf("Response: %d %s\n\n", resp.Status, resp.Body)

	// Invalid API key
	resp = handler(ctx, Request{
		Method:  "GET",
		Path:    "/users/me",
		Headers: map[string]string{"X-API-Key": "invalid"},
	})
	fmt.Printf("Response: %d %s\n\n", resp.Status, resp.Body)

	// Hit rate limit (alice makes 4 calls)
	for i := 0; i < 4; i++ {
		resp = handler(ctx, Request{
			Method:  "GET",
			Path:    "/data",
			Headers: map[string]string{"X-API-Key": "key-alice"},
		})
		fmt.Printf("Call %d: %d\n", i+1, resp.Status)
	}

	// Use standard library - this IS the pattern
	_ = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})
}

// =============================================================================
// TRADEOFFS
// =============================================================================
//
// COMMAND:
//   ✅ Decouples invoker from receiver — the queue doesn't know what the command does.
//   ✅ Queuing, scheduling, logging, retry — all free with the struct approach.
//   ✅ Undo/redo with CommandHistory.
//   ❌ Many small command types — type explosion if taken too far.
//   ❌ Commands with shared mutable state need synchronization.
//   USE WHEN: need undo/redo (editors, games), command queuing, transactional scripts.
//   AVOID: when a plain function call suffices.
//
// CHAIN OF RESPONSIBILITY (MIDDLEWARE):
//   ✅ Each middleware has one responsibility — logging, auth, rate-limit.
//   ✅ Order is composable — change behavior by reordering middleware.
//   ✅ Easy to add/remove concerns without changing handler or other middlewares.
//   ❌ Debugging: where did the request stop? Add correlation IDs.
//   ❌ Middleware that modifies the request can have surprising effects downstream.
//   ❌ Panics in a middleware before defer → can skip subsequent middlewares.
//   USE WHEN: HTTP/gRPC middleware, input validation pipelines, plugin systems.
//
// REAL-WORLD GO:
//   COMMAND:
//   - database migrations: each migration is a Command with Up/Down
//   - task queues (asynq, river): task handler = command, queue = invoker
//   - urfave/cli actions, cobra commands
//   CHAIN:
//   - net/http middleware (gorilla/mux, chi, echo all use this)
//   - gRPC interceptors (same pattern, different types)
//   - database/sql: query hooks
//   - go-chi/chi — router is a middleware chain
// =============================================================================
