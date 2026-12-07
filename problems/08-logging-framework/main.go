package main

import (
	"fmt"
	"sync"
)

func main() {
	fmt.Println("=== Logging Framework LLD Demo ===")

	// Create output destinations
	console := NewConsoleOutput()
	file, err := NewFileOutput("/tmp/app.log")
	if err != nil {
		fmt.Printf("Failed to create file output: %v\n", err)
		return
	}
	defer file.File.Close()

	// Create logger with multiple destinations
	logger := NewLogManager([]OutputDestination{console, file})

	fmt.Println("Logging messages at different levels...")

	// Log various messages
	logger.LogMessage("Application started", LogLevelInfo)
	logger.LogMessage("Connecting to database", LogLevelDebug)
	logger.LogMessage("Database connection failed", LogLevelError)
	logger.LogMessage("Retrying connection...", LogLevelWarning)
	logger.LogMessage("Connection successful", LogLevelInfo)
	logger.LogMessage("Processing request #12345", LogLevelDebug)
	logger.LogMessage("Request completed in 45ms", LogLevelInfo)
	logger.LogMessage("Cache miss for key: user:1234", LogLevelDebug)
	logger.LogMessage("Critical system failure", LogLevelFatal)
	logger.LogMessage("Application shutting down", LogLevelInfo)

	fmt.Println("\n--- Retrieving Logs ---")

	// Get and display all logs
	fmt.Printf("Total logs stored: %d\n", len(logger.logs))

	// Get a specific log
	for id, log := range logger.logs {
		fmt.Printf("Log %s: [%s] %s\n", id, log.Level, log.Message)
		break // Just show first one
	}

	// Demonstrate thread-safe concurrent logging
	fmt.Println("\n--- Concurrent Logging Test ---")
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			logger.LogMessage(
				fmt.Sprintf("Concurrent log from goroutine %d", n),
				LogLevelInfo,
			)
		}(i)
	}
	wg.Wait()

	fmt.Printf("Total logs after concurrency test: %d\n", len(logger.logs))

	fmt.Println("\n--- File Output Check ---")
	fmt.Println("Logs written to /tmp/app.log")
	fmt.Println("Use: cat /tmp/app.log")

	fmt.Println("\n--- Level Filter Test (min level = WARNING) ---")
	logger2 := NewLogManager([]OutputDestination{console})
	logger2.SetLevel(LogLevelWarning)
	logger2.LogMessage("this DEBUG msg is dropped", LogLevelDebug)
	logger2.LogMessage("this INFO msg is dropped", LogLevelInfo)
	logger2.LogMessage("this WARNING msg passes", LogLevelWarning)
	logger2.LogMessage("this ERROR msg passes", LogLevelError)

	fmt.Println("\n--- Singleton Test ---")
	logger3 := NewLogManager([]OutputDestination{console})
	fmt.Println("NewLogManager returns same instance:", logger2 == logger3)
	fmt.Println("shared log count:", len(logger3.logs))

	fmt.Println("\n=== Demo Complete ===")
}
