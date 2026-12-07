package main

import (
	"strings"
	"sync"
	"testing"
)

// setupTestLogger creates a logger with just console output for testing.
func setupTestLogger() *LogManager {
	return NewLogManager([]OutputDestination{NewConsoleOutput()})
}

// Test: LogMessage stores logs
func TestLogManager_LogMessage(t *testing.T) {
	lm := setupTestLogger()
	lm.LogMessage("test message", LogLevelInfo)

	if len(lm.logs) != 1 {
		t.Fatalf("expected 1 log, got %d", len(lm.logs))
	}

	// Verify log content
	var found bool
	for _, log := range lm.logs {
		if log.Message == "test message" && log.Level == LogLevelInfo {
			found = true
			break
		}
	}
	if !found {
		t.Error("log not found with expected message and level")
	}
}

// Test: GetLog retrieves stored log
func TestLogManager_GetLog(t *testing.T) {
	lm := setupTestLogger()
	lm.LogMessage("find me", LogLevelDebug)

	// Get the first log ID
	var id string
	for k := range lm.logs {
		id = k
		break
	}

	log, err := lm.GetLog(id)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if log.Message != "find me" {
		t.Errorf("expected 'find me', got '%s'", log.Message)
	}
}

// Test: GetLog returns error for missing log
func TestLogManager_GetLog_NotFound(t *testing.T) {
	lm := setupTestLogger()
	_, err := lm.GetLog("nonexistent")
	if err != ErrLogNotFound {
		t.Fatalf("expected ErrLogNotFound, got: %v", err)
	}
}

// Test: Multiple log levels
func TestLogManager_LogLevels(t *testing.T) {
	lm := setupTestLogger()

	levels := []LogLevel{
		LogLevelDebug,
		LogLevelInfo,
		LogLevelWarning,
		LogLevelError,
		LogLevelFatal,
	}

	for _, level := range levels {
		lm.LogMessage("test", level)
	}

	if len(lm.logs) != 5 {
		t.Fatalf("expected 5 logs, got %d", len(lm.logs))
	}
}

// Test: Concurrent logging
func TestLogManager_ConcurrentLogging(t *testing.T) {
	lm := setupTestLogger()
	var wg sync.WaitGroup

	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			lm.LogMessage("concurrent", LogLevelInfo)
		}(i)
	}

	wg.Wait()

	if len(lm.logs) != 100 {
		t.Errorf("expected 100 logs, got %d", len(lm.logs))
	}
}

// Test: Multiple output destinations
func TestLogManager_MultipleDestinations(t *testing.T) {
	// Create a mock destination that counts logs
	mock1 := &mockDestination{}
	mock2 := &mockDestination{}

	lm := NewLogManager([]OutputDestination{mock1, mock2})
	lm.LogMessage("test", LogLevelInfo)

	if mock1.count != 1 {
		t.Errorf("expected mock1 to receive 1 log, got %d", mock1.count)
	}
	if mock2.count != 1 {
		t.Errorf("expected mock2 to receive 1 log, got %d", mock2.count)
	}
}

type mockDestination struct {
	count int
	mu    sync.Mutex
}

func (m *mockDestination) Log(l *Log) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.count++
	return nil
}

// Test: Log struct formatting
func TestLog_String(t *testing.T) {
	log := NewLog(LogLevelError, "something broke")
	str := log.String()

	if !strings.Contains(str, "ERROR") {
		t.Error("expected string to contain level")
	}
	if !strings.Contains(str, "something broke") {
		t.Error("expected string to contain message")
	}
}

// Test: LogLevel constants
func TestLogLevel_Constants(t *testing.T) {
	if string(LogLevelDebug) != "DEBUG" {
		t.Error("unexpected debug level value")
	}
	if string(LogLevelFatal) != "FATAL" {
		t.Error("unexpected fatal level value")
	}
}
