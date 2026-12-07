// =============================================================================
// STRUCTURAL PATTERN 1: ADAPTER
// =============================================================================
//
// CLASSIC DEFINITION (GoF):
//   Convert the interface of a class into another interface clients expect.
//   Adapter lets classes work together that couldn't otherwise because of
//   incompatible interfaces.
//
// GO ADAPTATION:
//   Because Go uses implicit interface satisfaction, adapters are extremely
//   lightweight. A thin wrapper struct (or even a function type) that
//   implements the target interface and delegates to the adaptee is all you need.
//   No "implements" keyword, no inheritance.
//
// IS IT DIFFERENT FROM CLASSIC?
//   The concept is identical. The Go version is simpler because:
//   1. No abstract class hierarchy — just an interface.
//   2. Function adapters: if the interface has one method, a func type can
//      satisfy it (e.g., http.HandlerFunc adapts a func to http.Handler).
//
// =============================================================================

package structural

import (
	"fmt"
	"io"
	"log"
	"os"
	"strings"
)

// ─────────────────────────────────────────────────────────────────────────────
// EXAMPLE 1: Struct Adapter
// Scenario: Your code expects a Logger interface, but you have a third-party
// library that uses a completely different API.
// ─────────────────────────────────────────────────────────────────────────────

// Target interface — what YOUR code expects
type AppLogger interface {
	Info(msg string)
	Error(msg string)
	Debug(msg string)
}

// Adaptee — a third-party library with incompatible interface
// (you cannot modify this)
type ThirdPartyLogger struct {
	prefix string
}

func (l *ThirdPartyLogger) WriteLog(level int, message string) {
	levelStr := map[int]string{0: "DEBUG", 1: "INFO", 2: "ERROR"}[level]
	fmt.Printf("[%s] %s: %s\n", l.prefix, levelStr, message)
}

// Adapter — wraps ThirdPartyLogger, implements AppLogger
type ThirdPartyLoggerAdapter struct {
	adaptee *ThirdPartyLogger
}

func NewThirdPartyLoggerAdapter(prefix string) AppLogger {
	return &ThirdPartyLoggerAdapter{
		adaptee: &ThirdPartyLogger{prefix: prefix},
	}
}

func (a *ThirdPartyLoggerAdapter) Info(msg string)  { a.adaptee.WriteLog(1, msg) }
func (a *ThirdPartyLoggerAdapter) Error(msg string) { a.adaptee.WriteLog(2, msg) }
func (a *ThirdPartyLoggerAdapter) Debug(msg string) { a.adaptee.WriteLog(0, msg) }

// ─────────────────────────────────────────────────────────────────────────────
// EXAMPLE 2: Function Type Adapter (Go-specific idiom)
// Scenario: http.HandlerFunc is this pattern — a func type that satisfies
// the http.Handler interface.
// ─────────────────────────────────────────────────────────────────────────────

// Target interface with a single method
type Handler interface {
	Handle(request string) string
}

// HandlerFunc is a function type that implements Handler.
// This is exactly how http.HandlerFunc works in the stdlib.
type HandlerFunc func(request string) string

func (f HandlerFunc) Handle(request string) string {
	return f(request)
}

// Router expects a Handler — can now accept both structs and functions.
type Router struct {
	routes map[string]Handler
}

func NewRouter() *Router { return &Router{routes: make(map[string]Handler)} }

func (r *Router) Register(path string, h Handler) {
	r.routes[path] = h
}

func (r *Router) Dispatch(path, req string) string {
	h, ok := r.routes[path]
	if !ok {
		return "404 not found"
	}
	return h.Handle(req)
}

// ─────────────────────────────────────────────────────────────────────────────
// EXAMPLE 3: io.Reader adapter — adapting a string to io.Reader
// This is exactly what strings.NewReader does in the stdlib.
// ─────────────────────────────────────────────────────────────────────────────

// Imagine a function that expects an io.Reader:
func processData(r io.Reader) {
	buf := make([]byte, 128)
	n, _ := r.Read(buf)
	fmt.Printf("processed %d bytes: %s\n", n, buf[:n])
}

// You have a string — use strings.NewReader as the adapter:
func StringToReaderDemo() {
	data := "hello world"
	processData(strings.NewReader(data)) // strings.NewReader IS the adapter
}

// ─────────────────────────────────────────────────────────────────────────────
// EXAMPLE 4: Adapting stdlib log.Logger to AppLogger
// ─────────────────────────────────────────────────────────────────────────────

type StdlibLoggerAdapter struct {
	logger *log.Logger
}

func NewStdlibLoggerAdapter() AppLogger {
	return &StdlibLoggerAdapter{
		logger: log.New(os.Stderr, "", log.LstdFlags),
	}
}

func (a *StdlibLoggerAdapter) Info(msg string)  { a.logger.Printf("[INFO]  %s", msg) }
func (a *StdlibLoggerAdapter) Error(msg string) { a.logger.Printf("[ERROR] %s", msg) }
func (a *StdlibLoggerAdapter) Debug(msg string) { a.logger.Printf("[DEBUG] %s", msg) }

// ─────────────────────────────────────────────────────────────────────────────
// DEMO
// ─────────────────────────────────────────────────────────────────────────────

func AdapterDemo() {
	// Struct adapter
	logger := NewThirdPartyLoggerAdapter("MyApp")
	logger.Info("server started")
	logger.Error("connection refused")
	logger.Debug("processing request")

	// Function type adapter
	router := NewRouter()

	// Register a plain function as a handler (adapted via HandlerFunc)
	router.Register("/hello", HandlerFunc(func(req string) string {
		return "Hello, " + req + "!"
	}))

	// Register a struct that implements Handler
	router.Register("/bye", HandlerFunc(func(req string) string {
		return "Goodbye, " + req + "!"
	}))

	fmt.Println(router.Dispatch("/hello", "World"))
	fmt.Println(router.Dispatch("/bye", "World"))
	fmt.Println(router.Dispatch("/unknown", ""))

	StringToReaderDemo()
}

// =============================================================================
// TRADEOFFS
// =============================================================================
//
// WHEN TO USE:
//   - Integrating third-party libraries with your internal interfaces.
//   - Migrating from one implementation to another gradually.
//   - Writing code against interfaces you don't own (testing: mock adapters).
//   - Standardizing disparate implementations under a single interface.
//
// WHEN NOT TO USE:
//   - ❌ When you can modify both sides — just align the interfaces.
//   - ❌ When the adaptation is so complex that the adapter becomes a rewrite
//       — consider wrapping at a higher level instead.
//
// PITFALLS:
//   - Adapter can become a "translation layer" that's hard to test if it does
//     too much logic. Keep adapters thin — just translation, no business logic.
//   - Too many adapters = your interfaces are badly designed. Rethink the interfaces.
//
// REAL-WORLD GO:
//   - http.HandlerFunc — adapts func(ResponseWriter, *Request) to http.Handler
//   - strings.NewReader — adapts string to io.Reader
//   - bytes.NewReader — adapts []byte to io.Reader
//   - io.MultiReader — adapts multiple Readers into one
//   - database/sql — driver adapters for each DB (mysql, postgres)
//   - Any "bridge" between your code and a third-party SDK
// =============================================================================
