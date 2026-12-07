// =============================================================================
// STRUCTURAL PATTERN 2: DECORATOR
// STRUCTURAL PATTERN 3: PROXY
// =============================================================================
//
// These two are often confused. Both wrap an object with the same interface.
// The INTENT is different:
//
//   DECORATOR: adds new behavior/responsibility to the wrapped object.
//              (add logging, caching, rate-limiting ON TOP of existing behavior)
//
//   PROXY:     controls ACCESS to the wrapped object.
//              (auth, lazy init, remote proxy, circuit breaker)
//
// In Go, both look almost identical structurally. The names in code and the
// intent in comments are what distinguish them.
//
// GO ADAPTATION:
//   In Go, the wrapping is done via an interface + a struct that holds the
//   "inner" object. Since interfaces are implicit, you can decorate any type
//   that satisfies the interface — including third-party types — without
//   modifying them.
//
// IS IT DIFFERENT FROM CLASSIC?
//   Same concept. Go version is simpler — no abstract Component class,
//   no abstract Decorator class. Just: "implement the interface, hold the inner."
//
// =============================================================================

package structural

import (
	"fmt"
	"sync"
	"time"
)

// ─────────────────────────────────────────────────────────────────────────────
// SHARED COMPONENT INTERFACE
// ─────────────────────────────────────────────────────────────────────────────

type UserRepository interface {
	GetUser(id string) (*User, error)
	SaveUser(u *User) error
}

type User struct {
	ID    string
	Name  string
	Email string
}

// ─────────────────────────────────────────────────────────────────────────────
// CONCRETE COMPONENT (the real implementation)
// ─────────────────────────────────────────────────────────────────────────────

type PostgresUserRepo struct {
	dsn string
}

func NewPostgresUserRepo(dsn string) *PostgresUserRepo {
	return &PostgresUserRepo{dsn: dsn}
}

func (r *PostgresUserRepo) GetUser(id string) (*User, error) {
	// Simulate DB call
	time.Sleep(10 * time.Millisecond)
	if id == "unknown" {
		return nil, fmt.Errorf("user %q not found", id)
	}
	return &User{ID: id, Name: "Alice", Email: "alice@example.com"}, nil
}

func (r *PostgresUserRepo) SaveUser(u *User) error {
	time.Sleep(5 * time.Millisecond)
	fmt.Printf("DB: saved user %s\n", u.ID)
	return nil
}

// =============================================================================
// DECORATOR EXAMPLES
// =============================================================================

// ─────────────────────────────────────────────────────────────────────────────
// DECORATOR 1: Logging — adds observability without changing business logic
// ─────────────────────────────────────────────────────────────────────────────

type LoggingUserRepo struct {
	inner  UserRepository
	logger AppLogger
}

func NewLoggingUserRepo(inner UserRepository, logger AppLogger) UserRepository {
	return &LoggingUserRepo{inner: inner, logger: logger}
}

func (r *LoggingUserRepo) GetUser(id string) (*User, error) {
	start := time.Now()
	u, err := r.inner.GetUser(id)
	elapsed := time.Since(start)
	if err != nil {
		r.logger.Error(fmt.Sprintf("GetUser(%s) failed after %v: %v", id, elapsed, err))
	} else {
		r.logger.Info(fmt.Sprintf("GetUser(%s) OK in %v", id, elapsed))
	}
	return u, err
}

func (r *LoggingUserRepo) SaveUser(u *User) error {
	start := time.Now()
	err := r.inner.SaveUser(u)
	r.logger.Info(fmt.Sprintf("SaveUser(%s) took %v err=%v", u.ID, time.Since(start), err))
	return err
}

// ─────────────────────────────────────────────────────────────────────────────
// DECORATOR 2: Caching — adds read-through cache
// ─────────────────────────────────────────────────────────────────────────────

type CachingUserRepo struct {
	inner UserRepository
	mu    sync.RWMutex
	cache map[string]*User
}

func NewCachingUserRepo(inner UserRepository) UserRepository {
	return &CachingUserRepo{
		inner: inner,
		cache: make(map[string]*User),
	}
}

func (r *CachingUserRepo) GetUser(id string) (*User, error) {
	r.mu.RLock()
	if u, ok := r.cache[id]; ok {
		r.mu.RUnlock()
		fmt.Printf("CACHE HIT: user %s\n", id)
		return u, nil
	}
	r.mu.RUnlock()

	u, err := r.inner.GetUser(id)
	if err != nil {
		return nil, err
	}

	r.mu.Lock()
	r.cache[id] = u
	r.mu.Unlock()

	fmt.Printf("CACHE MISS: loaded user %s\n", id)
	return u, nil
}

func (r *CachingUserRepo) SaveUser(u *User) error {
	err := r.inner.SaveUser(u)
	if err == nil {
		r.mu.Lock()
		r.cache[u.ID] = u // update cache on successful write
		r.mu.Unlock()
	}
	return err
}

// ─────────────────────────────────────────────────────────────────────────────
// DECORATOR 3: Metrics — adds instrumentation
// ─────────────────────────────────────────────────────────────────────────────

type MetricsUserRepo struct {
	inner UserRepository
	gets  int64
	saves int64
	mu    sync.Mutex
}

func NewMetricsUserRepo(inner UserRepository) *MetricsUserRepo {
	return &MetricsUserRepo{inner: inner}
}

func (r *MetricsUserRepo) GetUser(id string) (*User, error) {
	r.mu.Lock()
	r.gets++
	r.mu.Unlock()
	return r.inner.GetUser(id)
}

func (r *MetricsUserRepo) SaveUser(u *User) error {
	r.mu.Lock()
	r.saves++
	r.mu.Unlock()
	return r.inner.SaveUser(u)
}

func (r *MetricsUserRepo) Stats() (gets, saves int64) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.gets, r.saves
}

// =============================================================================
// PROXY EXAMPLES
// =============================================================================

// ─────────────────────────────────────────────────────────────────────────────
// PROXY 1: Auth Proxy — controls access based on permission
// ─────────────────────────────────────────────────────────────────────────────

var ErrUnauthorized = fmt.Errorf("unauthorized")

type AuthUserRepo struct {
	inner  UserRepository
	userID string // current actor
	admins map[string]bool
}

func NewAuthUserRepo(inner UserRepository, currentUserID string, admins []string) UserRepository {
	m := make(map[string]bool)
	for _, a := range admins {
		m[a] = true
	}
	return &AuthUserRepo{inner: inner, userID: currentUserID, admins: m}
}

func (r *AuthUserRepo) GetUser(id string) (*User, error) {
	// Users can only read themselves; admins can read anyone
	if r.userID != id && !r.admins[r.userID] {
		return nil, fmt.Errorf("GetUser(%s) by %s: %w", id, r.userID, ErrUnauthorized)
	}
	return r.inner.GetUser(id)
}

func (r *AuthUserRepo) SaveUser(u *User) error {
	if !r.admins[r.userID] {
		return fmt.Errorf("SaveUser by %s: %w", r.userID, ErrUnauthorized)
	}
	return r.inner.SaveUser(u)
}

// ─────────────────────────────────────────────────────────────────────────────
// PROXY 2: Circuit Breaker Proxy — controls access under failure conditions
// ─────────────────────────────────────────────────────────────────────────────

type CircuitState int

const (
	CircuitClosed   CircuitState = iota // normal — requests flow through
	CircuitOpen                         // tripped — requests rejected immediately
	CircuitHalfOpen                     // testing — one request let through
)

type CircuitBreakerRepo struct {
	inner        UserRepository
	mu           sync.Mutex
	state        CircuitState
	failures     int
	threshold    int
	lastFailure  time.Time
	resetTimeout time.Duration
}

func NewCircuitBreakerRepo(inner UserRepository, threshold int, resetTimeout time.Duration) UserRepository {
	return &CircuitBreakerRepo{
		inner:        inner,
		state:        CircuitClosed,
		threshold:    threshold,
		resetTimeout: resetTimeout,
	}
}

var ErrCircuitOpen = fmt.Errorf("circuit open — service unavailable")

func (r *CircuitBreakerRepo) GetUser(id string) (*User, error) {
	if err := r.allow(); err != nil {
		return nil, err
	}
	u, err := r.inner.GetUser(id)
	r.record(err)
	return u, err
}

func (r *CircuitBreakerRepo) SaveUser(u *User) error {
	if err := r.allow(); err != nil {
		return err
	}
	err := r.inner.SaveUser(u)
	r.record(err)
	return err
}

func (r *CircuitBreakerRepo) allow() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	switch r.state {
	case CircuitOpen:
		if time.Since(r.lastFailure) > r.resetTimeout {
			r.state = CircuitHalfOpen
			return nil
		}
		return ErrCircuitOpen
	default:
		return nil
	}
}

func (r *CircuitBreakerRepo) record(err error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err != nil {
		r.failures++
		r.lastFailure = time.Now()
		if r.failures >= r.threshold {
			fmt.Println("CIRCUIT BREAKER: tripping open")
			r.state = CircuitOpen
		}
	} else {
		r.failures = 0
		r.state = CircuitClosed
	}
}

// =============================================================================
// DEMO — COMPOSING DECORATORS
// =============================================================================
//
// The power of decorators: compose them in any order, any combination.
// The outermost layer runs first.

func DecoratorProxyDemo() {
	// Build the stack from inner to outer:
	// Postgres → Metrics → Cache → Logging → Auth (outermost)

	pg := NewPostgresUserRepo("postgres://localhost/mydb")

	metrics := NewMetricsUserRepo(pg)     // innermost decorator
	cached := NewCachingUserRepo(metrics) // wraps metrics
	logAdapter := NewThirdPartyLoggerAdapter("USER-REPO")
	logged := NewLoggingUserRepo(cached, logAdapter)              // wraps cached
	authed := NewAuthUserRepo(logged, "alice", []string{"alice"}) // proxy outermost

	// alice is an admin — can do everything
	u, err := authed.GetUser("bob")
	fmt.Printf("user=%+v err=%v\n", u, err)

	u, err = authed.GetUser("bob") // cache hit this time
	fmt.Printf("user=%+v err=%v\n", u, err)

	_ = authed.SaveUser(&User{ID: "charlie", Name: "Charlie", Email: "charlie@example.com"})

	gets, saves := metrics.Stats()
	fmt.Printf("metrics: gets=%d saves=%d\n", gets, saves)

	// Non-admin trying to save — rejected by auth proxy
	regularUserRepo := NewAuthUserRepo(logged, "bob", []string{"alice"})
	err = regularUserRepo.SaveUser(&User{ID: "alice", Name: "Alice 2.0"})
	fmt.Println("regular user save:", err)
}

// =============================================================================
// TRADEOFFS
// =============================================================================
//
// DECORATOR:
//   ✅ Open/Closed Principle — add behavior without modifying the original.
//   ✅ Composable — combine decorators freely (logging + caching + metrics).
//   ✅ Single Responsibility — each decorator does one thing.
//   ❌ Long chains are hard to debug — which layer caused the error?
//   ❌ Interface bloat — every method must be forwarded. In Go this is tedious
//      for wide interfaces (30+ methods). Use embedding to forward with Go 1.22+
//      promoted methods. Or accept the boilerplate.
//   ❌ Order matters — logging outside cache vs inside cache gives different data.
//
// PROXY:
//   ✅ Controls access without changing the real object.
//   ✅ Transparent to the client.
//   ❌ Same boilerplate issue as Decorator.
//   ❌ Auth logic in a proxy is deceptive if not documented — callers don't
//      know WHY they got ErrUnauthorized without context.
//
// DECORATOR vs PROXY:
//   Decorator: "I'll do what you do PLUS something extra."
//   Proxy:     "I'll decide WHETHER to let your call through."
//
// REAL-WORLD GO:
//   - net/http middleware is the Decorator pattern:
//     handler = loggingMiddleware(authMiddleware(rateLimitMiddleware(realHandler)))
//   - bufio.NewReader(r) — Decorator adding buffering to any io.Reader
//   - gzip.NewWriter(w) — Decorator adding compression to any io.Writer
//   - tls.Client(conn, cfg) — Proxy that controls/encrypts the underlying conn
//   - database/sql connection pooling is a Proxy over individual connections
//   - Circuit breakers in resilience4j, gobreaker library — Proxy pattern
// =============================================================================
