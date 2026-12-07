Functional Requirements
- The logging framework should support different log levels, such as DEBUG, INFO, WARNING, ERROR, and FATAL.
- It should allow logging messages with a timestamp, log level, and message content.
- The framework should support multiple output destinations, such as console, file, and database.
- It should provide a configuration mechanism to set the log level and output destination.
- The logging framework should be thread-safe to handle concurrent logging from multiple threads.
- It should be extensible to accommodate new log levels and output destinations in the future.


Phase 1
Clarifications: 
- Regarding configuration mechanism to set the log level and output destination, i am assuming that we can set multiple output destination but only one log level


Phase 2
Entities: 
- Log(ID, LogLevel, Timestamp, Message)
- LogLevel (Enum)
- OutputDestination (Interface)
- LogManager() Singleton


Phase 3
Relationships:
- LogManager -- has -> logs
- LogManager -- has -> OutputDestinations


Phase 4
Core Data Structures:
- Using map to store Log Structs


Phase 5
Public API:
- LogMessage(logLevel, message)
- GetLog(LogID)