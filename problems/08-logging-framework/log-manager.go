package main

import "sync"

type LoggerSystem interface {
	LogMessage(message string, level LogLevel)
	GetLog(id string) (*Log, error)
}

// Compile-time check: LogManager implements LoggerSystem.
var _ LoggerSystem = (*LogManager)(nil)

// levelRank orders levels for filtering; higher = more severe.
func levelRank(l LogLevel) int {
	switch l {
	case LogLevelDebug:
		return 0
	case LogLevelInfo:
		return 1
	case LogLevelWarning:
		return 2
	case LogLevelError:
		return 3
	case LogLevelFatal:
		return 4
	}
	return -1
}

// LogManager is a singleton: one shared config (level, destinations) and a
// single write-ordering point for file output.
type LogManager struct {
	mu           sync.RWMutex
	logs         map[string]*Log
	destinations []OutputDestination
	minLevel     LogLevel // logs below this level are dropped
}

var (
	instance *LogManager
	once     sync.Once
)

// GetInstance returns the process-wide logger. Setup happens exactly once;
// later calls see the same destinations and level.
func GetInstance(destinations []OutputDestination, minLevel LogLevel) *LogManager {
	once.Do(func() {
		instance = &LogManager{
			logs:         make(map[string]*Log),
			destinations: destinations,
			minLevel:     minLevel,
		}
	})
	return instance
}

func NewLogManager(destinations []OutputDestination) *LogManager {
	return GetInstance(destinations, LogLevelDebug)
}

// SetLevel changes the filter at runtime (e.g. crank to DEBUG in an incident).
func (lm *LogManager) SetLevel(l LogLevel) {
	lm.mu.Lock()
	defer lm.mu.Unlock()
	lm.minLevel = l
}

func (lm *LogManager) LogMessage(message string, level LogLevel) {
	// Phase 1: filter + create under a short lock.
	lm.mu.RLock()
	drop := levelRank(level) < levelRank(lm.minLevel)
	lm.mu.RUnlock()
	if drop {
		return
	}

	log := NewLog(level, message)

	lm.mu.Lock()
	lm.logs[log.LogID] = log
	lm.mu.Unlock()

	// Phase 2: fan out to destinations WITHOUT holding the lock —
	// destination I/O (file, network, DB) must never block other loggers.
	// Per-destination isolation: one failing sink doesn't stop the rest.
	for _, dest := range lm.destinationsSnapshot() {
		_ = dest.Log(log) // error swallowed: logging must never panic the app
	}
}

func (lm *LogManager) destinationsSnapshot() []OutputDestination {
	lm.mu.RLock()
	defer lm.mu.RUnlock()
	return append([]OutputDestination(nil), lm.destinations...)
}

func (lm *LogManager) GetLog(id string) (*Log, error) {
	lm.mu.RLock()
	defer lm.mu.RUnlock()
	log, ok := lm.logs[id]
	if !ok {
		return nil, ErrLogNotFound
	}
	return log, nil
}
