package main

import (
	"fmt"
	"sync/atomic"
	"time"
)

type LogLevel string

var (
	LogLevelDebug   LogLevel = "DEBUG"
	LogLevelInfo    LogLevel = "INFO"
	LogLevelWarning LogLevel = "WARNING"
	LogLevelError   LogLevel = "ERROR"
	LogLevelFatal   LogLevel = "FATAL"
)

type Log struct {
	LogID     string
	Level     LogLevel
	Message   string
	Timestamp time.Time
}

func NewLog(level LogLevel, message string) *Log {
	return &Log{
		LogID:     generateLogID(),
		Level:     level,
		Message:   message,
		Timestamp: time.Now(),
	}
}

func (l *Log) String() string {
	return fmt.Sprintf("[%s] %s (%s)", l.Level, l.Message, l.Timestamp.Format(time.RFC3339))
}

var logCounter int64

func generateLogID() string {
	return fmt.Sprintf("Log-%d", atomic.AddInt64(&logCounter, 1))
}
