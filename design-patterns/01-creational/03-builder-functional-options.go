// =============================================================================
// CREATIONAL PATTERN 3: BUILDER + FUNCTIONAL OPTIONS
// =============================================================================
//
// CLASSIC DEFINITION (GoF):
//   Separate the construction of a complex object from its representation,
//   so the same construction process can create different representations.
//
// GO ADAPTATION:
//   Go has TWO idiomatic approaches to the builder problem:
//
//   A) METHOD-CHAINING BUILDER — classic GoF feel
//      A separate Builder struct accumulates state, then Build() creates the object.
//
//   B) FUNCTIONAL OPTIONS (Rob Pike / Dave Cheney pattern) — idiomatic Go
//      Constructor takes variadic Option functions. Each option sets one field.
//      This is the PREFERRED pattern in modern Go libraries.
//
//   C) OPTIONS STRUCT — simpler but less extensible
//      Constructor takes a Config/Options struct. Caller fills it in.
//
// IS IT DIFFERENT FROM CLASSIC?
//   Functional Options is unique to Go — it doesn't exist in Java/C++ because
//   they lack first-class functions in the same way. It's more Go-idiomatic
//   than the classic builder because it avoids a separate builder type.
//
// =============================================================================

package creational

import (
	"crypto/tls"
	"fmt"
	"net/http"
	"time"
)

// =============================================================================
// APPROACH A: METHOD-CHAINING BUILDER (GoF style)
// =============================================================================

// Product: a complex HTTP client config
type HTTPClientConfig struct {
	baseURL         string
	timeout         time.Duration
	maxRetries      int
	headers         map[string]string
	tlsConfig       *tls.Config
	followRedirects bool
}

// Builder: accumulates configuration
type HTTPClientBuilder struct {
	cfg HTTPClientConfig
	err error // first error wins (builder error accumulation)
}

func NewHTTPClientBuilder(baseURL string) *HTTPClientBuilder {
	return &HTTPClientBuilder{
		cfg: HTTPClientConfig{
			baseURL:         baseURL,
			timeout:         30 * time.Second,
			maxRetries:      3,
			headers:         make(map[string]string),
			followRedirects: true,
		},
	}
}

// Each method returns the builder for chaining.
func (b *HTTPClientBuilder) WithTimeout(d time.Duration) *HTTPClientBuilder {
	if d <= 0 {
		b.err = fmt.Errorf("timeout must be positive, got %v", d)
	}
	b.cfg.timeout = d
	return b
}

func (b *HTTPClientBuilder) WithMaxRetries(n int) *HTTPClientBuilder {
	if n < 0 {
		b.err = fmt.Errorf("maxRetries must be >= 0, got %d", n)
	}
	b.cfg.maxRetries = n
	return b
}

func (b *HTTPClientBuilder) WithHeader(key, value string) *HTTPClientBuilder {
	b.cfg.headers[key] = value
	return b
}

func (b *HTTPClientBuilder) WithTLS(cfg *tls.Config) *HTTPClientBuilder {
	b.cfg.tlsConfig = cfg
	return b
}

func (b *HTTPClientBuilder) NoRedirects() *HTTPClientBuilder {
	b.cfg.followRedirects = false
	return b
}

// Build validates and produces the final product.
func (b *HTTPClientBuilder) Build() (*HTTPClientConfig, error) {
	if b.err != nil {
		return nil, b.err
	}
	if b.cfg.baseURL == "" {
		return nil, fmt.Errorf("baseURL is required")
	}
	cfg := b.cfg // copy to prevent mutation after Build
	return &cfg, nil
}

// =============================================================================
// APPROACH B: FUNCTIONAL OPTIONS (idiomatic Go — PREFERRED)
// =============================================================================
// This is the pattern used by grpc-go, zap, cobra, urfave/cli, etc.

type Server struct {
	host        string
	port        int
	timeout     time.Duration
	maxConns    int
	tls         bool
	middlewares []func(http.Handler) http.Handler
}

// Option is a function that configures a Server.
// The type alias makes the API read naturally: WithPort(8080).
type Option func(*Server)

// Option constructors — each sets exactly one thing.
func WithHost(host string) Option {
	return func(s *Server) { s.host = host }
}

func WithPort(port int) Option {
	return func(s *Server) { s.port = port }
}

func WithTimeout(d time.Duration) Option {
	return func(s *Server) { s.timeout = d }
}

func WithMaxConns(n int) Option {
	return func(s *Server) { s.maxConns = n }
}

func WithTLS() Option {
	return func(s *Server) { s.tls = true }
}

func WithMiddleware(mw func(http.Handler) http.Handler) Option {
	return func(s *Server) {
		s.middlewares = append(s.middlewares, mw)
	}
}

// NewServer applies all options over a default config.
// The key insight: defaults live in one place (here), not scattered.
func NewServer(opts ...Option) *Server {
	s := &Server{
		host:     "0.0.0.0", // sensible defaults
		port:     8080,
		timeout:  30 * time.Second,
		maxConns: 1000,
	}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

func (s *Server) Address() string {
	scheme := "http"
	if s.tls {
		scheme = "https"
	}
	return fmt.Sprintf("%s://%s:%d", scheme, s.host, s.port)
}

// =============================================================================
// APPROACH C: OPTIONS STRUCT (simpler, less extensible)
// =============================================================================
// Good for internal packages. Not great for public APIs because adding a field
// is a breaking change if callers use struct literals without field names.

type CacheOptions struct {
	MaxSize    int
	DefaultTTL time.Duration
	OnEvict    func(key, value string)
}

type SimpleCache struct {
	opts CacheOptions
	data map[string]string
}

func NewSimpleCache(opts CacheOptions) *SimpleCache {
	if opts.MaxSize == 0 {
		opts.MaxSize = 1000 // default
	}
	if opts.DefaultTTL == 0 {
		opts.DefaultTTL = 5 * time.Minute
	}
	return &SimpleCache{opts: opts, data: make(map[string]string)}
}

// =============================================================================
// DEMO
// =============================================================================

func BuilderDemo() {
	// A: Method-chaining builder
	clientCfg, err := NewHTTPClientBuilder("https://api.example.com").
		WithTimeout(10*time.Second).
		WithMaxRetries(5).
		WithHeader("Authorization", "Bearer token123").
		WithHeader("Content-Type", "application/json").
		NoRedirects().
		Build()
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("client config: timeout=%v retries=%d headers=%v\n",
		clientCfg.timeout, clientCfg.maxRetries, clientCfg.headers)

	// B: Functional options (clean caller API)
	s1 := NewServer() // all defaults
	s2 := NewServer(
		WithHost("127.0.0.1"),
		WithPort(9090),
		WithTLS(),
		WithTimeout(5*time.Second),
	)
	fmt.Println(s1.Address()) // http://0.0.0.0:8080
	fmt.Println(s2.Address()) // https://127.0.0.1:9090

	// C: Options struct
	cache := NewSimpleCache(CacheOptions{
		MaxSize:    500,
		DefaultTTL: 10 * time.Minute,
	})
	_ = cache
}

// =============================================================================
// COMPARISON: WHICH APPROACH TO USE?
// =============================================================================
//
// | Criterion              | Builder (A)      | Func Options (B) | Options Struct (C) |
// |------------------------|------------------|------------------|--------------------|
// | Readability            | Good             | Excellent        | Good               |
// | Backward compatible    | Good             | Excellent        | ❌ (struct literal) |
// | Validation             | Easy (Build())   | In constructor   | In constructor     |
// | Error accumulation     | Natural          | Must use errs    | Must use errs      |
// | Zero value works?      | Partial          | Yes              | Yes                |
// | Public API?            | OK               | ✅ Preferred     | Internal only      |
// | Library examples       | query builders   | grpc, zap, cobra | internal configs  |
//
// RULE OF THUMB:
//   - Public API / library: Functional Options (B)
//   - Complex validation, multi-step build: Builder (A)
//   - Internal package, 2-4 options: Options Struct (C)
//
// PITFALLS:
//   ❌ Builder: Mutable state between calls — clone in Build() to prevent post-build mutation.
//   ❌ Functional Options: No way to express "this option is required" cleanly.
//      Solution: validate in NewXxx, return (T, error).
//   ❌ Options Struct: Adding a new field to the struct breaks callers using
//      `MyOptions{field1: x, field2: y}` without field names (compile error).
//      Mitigation: always use named fields in struct literals.
//
// REAL-WORLD GO:
//   - grpc.Dial(..., grpc.WithInsecure(), grpc.WithTimeout(5*time.Second))
//   - zap.NewProduction(zap.WithCaller(true))
//   - http.NewRequest uses none of these — it's simple enough to not need a builder
//   - sql.Open — simple factory, options via DSN string (anti-pattern for complex config)
// =============================================================================
