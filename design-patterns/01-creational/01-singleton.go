// =============================================================================
// CREATIONAL PATTERN 1: SINGLETON
// =============================================================================
//
// CLASSIC DEFINITION (GoF):
//   Ensure a class has only one instance and provide a global point of access.
//
// GO ADAPTATION:
//   Go has no class constructors, so the classic "private constructor + static
//   getInstance()" trick doesn't apply. Instead, Go uses:
//     - sync.Once for lazy, concurrent-safe initialization
//     - Package-level variables for eager initialization
//   The pattern is SIMPLER in Go because sync.Once handles the double-checked
//   locking that classic implementations struggle to get right.
//
// IS IT DIFFERENT FROM CLASSIC?
//   Mechanically yes — no class, no private constructor. Conceptually no —
//   same goal: one instance, safe concurrent access.
//
// =============================================================================

package creational

import (
	"fmt"
	"sync"
)

// ─────────────────────────────────────────────────────────────────────────────
// APPROACH 1: sync.Once (RECOMMENDED — lazy, concurrent-safe)
// ─────────────────────────────────────────────────────────────────────────────

type Database struct {
	dsn string
}

func (db *Database) Query(q string) string {
	return fmt.Sprintf("[%s] result of: %s", db.dsn, q)
}

var (
	dbInstance *Database
	dbOnce     sync.Once
)

// GetDB returns the singleton Database. Safe to call from many goroutines.
// The first caller initializes it; subsequent callers get the same pointer.
func GetDB(dsn string) *Database {
	dbOnce.Do(func() {
		fmt.Println("initializing DB connection")
		dbInstance = &Database{dsn: dsn}
	})
	return dbInstance
}

// ─────────────────────────────────────────────────────────────────────────────
// APPROACH 2: package-level var (EAGER — initialized at program start)
// ─────────────────────────────────────────────────────────────────────────────

// For things that ALWAYS need to exist (like a logger), eager init is fine.
// Go's init() or package-level vars run before main().

var defaultLogger = &simpleLogger{prefix: "APP"}

type simpleLogger struct{ prefix string }

func (l *simpleLogger) Log(msg string) {
	fmt.Printf("[%s] %s\n", l.prefix, msg)
}

// ─────────────────────────────────────────────────────────────────────────────
// APPROACH 3: Struct-level singleton (NOT a global — testable)
// ─────────────────────────────────────────────────────────────────────────────

// Often the "singleton" is better expressed as a single instance
// managed by the caller (main or DI container), not a global.
// This is the most testable approach.

type Config struct {
	once  sync.Once
	value map[string]string
}

func (c *Config) Load(path string) {
	c.once.Do(func() {
		// load from file in real code
		c.value = map[string]string{"env": "production", "port": "8080"}
		fmt.Println("config loaded from", path)
	})
}

func (c *Config) Get(key string) string {
	return c.value[key]
}

// =============================================================================
// TRADEOFFS
// =============================================================================
//
// WHEN TO USE:
//   - Exactly one DB connection pool for the process
//   - One config loader (read once from disk/env)
//   - One metrics client per process
//   - One logger with shared state
//
// WHEN NOT TO USE:
//   - ❌ As a shortcut to avoid dependency injection — "I'll just make it global"
//   - ❌ Anything that needs to be mocked in tests (globals are hard to override)
//   - ❌ Multiple environments (test vs prod need different instances)
//
// PITFALLS:
//   - Global singletons hide dependencies. A function that calls GetDB() silently
//     depends on it. Prefer explicit injection.
//   - sync.Once cannot be reset — once initialized, always that value.
//     If you need re-init (e.g., config reload), use a mutex + flag instead.
//   - Eager package-level vars run even in tests — can cause unwanted side effects.
//
// REAL-WORLD GO:
//   - http.DefaultClient (package-level var — do NOT use in production code;
//     it has no timeout. It's a cautionary example.)
//   - database/sql.DB is a pool managed as a singleton by the caller
//   - prometheus.DefaultRegisterer
//
// =============================================================================
//
// DEMO:

func SingletonDemo() {
	// Both calls return the same instance — DSN from first call wins.
	db1 := GetDB("postgres://localhost/mydb")
	db2 := GetDB("postgres://other/db") // ignored — already initialized

	fmt.Println(db1 == db2) // true — same pointer
	fmt.Println(db1.Query("SELECT 1"))

	_ = db2

	cfg := &Config{}
	cfg.Load("/etc/app/config.yaml")
	cfg.Load("/etc/app/config.yaml") // second call is a no-op
	fmt.Println(cfg.Get("env"))
}
