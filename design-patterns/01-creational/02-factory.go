// =============================================================================
// CREATIONAL PATTERN 2: FACTORY METHOD + ABSTRACT FACTORY
// =============================================================================
//
// CLASSIC DEFINITION (GoF):
//   Factory Method: Define an interface for creating an object, but let
//   subclasses decide which class to instantiate.
//
//   Abstract Factory: Provide an interface for creating families of related
//   objects without specifying their concrete classes.
//
// GO ADAPTATION:
//   Go has no subclasses, so "let subclasses decide" becomes "let a function
//   or interface method decide based on a parameter". The factory is typically:
//     - A plain function (most common)
//     - A method on an interface (Abstract Factory)
//   There is NO need for a Factory class — a func IS the factory.
//
// IS IT DIFFERENT FROM CLASSIC?
//   Simpler. The GoF Factory Method pattern exists mainly to work around the
//   limitation that constructors can't be virtual in C++/Java. In Go, a function
//   is already first-class — you just pass or return functions.
//
// =============================================================================

package creational

import (
	"errors"
	"fmt"
)

// ─────────────────────────────────────────────────────────────────────────────
// SIMPLE FACTORY (not GoF, but most common in Go)
// ─────────────────────────────────────────────────────────────────────────────
// A constructor function that picks a concrete type based on input.
// Not technically a GoF pattern but used everywhere.

type Notifier interface {
	Send(to, message string) error
}

type EmailNotifier struct{ smtpHost string }
type SMSNotifier struct{ apiKey string }
type SlackNotifier struct{ webhookURL string }

func (e *EmailNotifier) Send(to, msg string) error {
	fmt.Printf("EMAIL to %s via %s: %s\n", to, e.smtpHost, msg)
	return nil
}
func (s *SMSNotifier) Send(to, msg string) error {
	fmt.Printf("SMS to %s: %s\n", to, msg)
	return nil
}
func (s *SlackNotifier) Send(to, msg string) error {
	fmt.Printf("SLACK #%s: %s\n", to, msg)
	return nil
}

type NotifierType string

const (
	Email NotifierType = "email"
	SMS   NotifierType = "sms"
	Slack NotifierType = "slack"
)

// NewNotifier is the simple factory function.
// The "factory logic" lives here, not in a Factory class.
func NewNotifier(t NotifierType, cfg map[string]string) (Notifier, error) {
	switch t {
	case Email:
		return &EmailNotifier{smtpHost: cfg["smtp_host"]}, nil
	case SMS:
		return &SMSNotifier{apiKey: cfg["api_key"]}, nil
	case Slack:
		return &SlackNotifier{webhookURL: cfg["webhook_url"]}, nil
	default:
		return nil, fmt.Errorf("unknown notifier type: %s", t)
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// FACTORY METHOD (GoF)
// ─────────────────────────────────────────────────────────────────────────────
// An interface that has a "Create" method. Different implementations of that
// interface produce different products. This is used when the factory itself
// needs to be swappable.

// Product interface
type Logger interface {
	Log(level, msg string)
}

// Factory interface (this is the "Factory Method" interface)
type LoggerFactory interface {
	Create() Logger
}

// Concrete products
type ConsoleLogger struct{}
type FileLogger struct{ path string }
type NullLogger struct{} // for tests — swallows everything

func (l *ConsoleLogger) Log(level, msg string) { fmt.Printf("[%s] %s\n", level, msg) }
func (l *FileLogger) Log(level, msg string)    { fmt.Printf("FILE(%s) [%s] %s\n", l.path, level, msg) }
func (l *NullLogger) Log(_, _ string)          {}

// Concrete factories
type ConsoleLoggerFactory struct{}
type FileLoggerFactory struct{ Path string }
type NullLoggerFactory struct{}

func (f *ConsoleLoggerFactory) Create() Logger { return &ConsoleLogger{} }
func (f *FileLoggerFactory) Create() Logger    { return &FileLogger{path: f.Path} }
func (f *NullLoggerFactory) Create() Logger    { return &NullLogger{} }

// Application uses the factory — doesn't know the concrete type.
type Application struct {
	logger  Logger
	factory LoggerFactory
}

func NewApplication(factory LoggerFactory) *Application {
	return &Application{
		factory: factory,
		logger:  factory.Create(),
	}
}

func (a *Application) Run() {
	a.logger.Log("INFO", "application started")
	a.logger.Log("DEBUG", "doing work")
}

// ─────────────────────────────────────────────────────────────────────────────
// ABSTRACT FACTORY (GoF)
// ─────────────────────────────────────────────────────────────────────────────
// A factory of factories — creates families of related objects.
// Classic use case: UI widgets per OS (Mac buttons vs Windows buttons).
// Go use case: infrastructure per cloud provider (AWS vs GCP).

// Product family 1: Storage
type BlobStorage interface {
	Put(key string, data []byte) error
	Get(key string) ([]byte, error)
}

// Product family 2: Queue
type MessageQueue interface {
	Enqueue(topic string, data []byte) error
	Dequeue(topic string) ([]byte, error)
}

// Abstract Factory interface
type InfraFactory interface {
	NewStorage() BlobStorage
	NewQueue() MessageQueue
}

// Concrete products for AWS
type S3Storage struct{ bucket string }
type SQSQueue struct{ region string }

func (s *S3Storage) Put(key string, data []byte) error {
	fmt.Printf("S3 PUT s3://%s/%s (%d bytes)\n", s.bucket, key, len(data))
	return nil
}
func (s *S3Storage) Get(key string) ([]byte, error) {
	fmt.Printf("S3 GET s3://%s/%s\n", s.bucket, key)
	return []byte("fake-data"), nil
}
func (q *SQSQueue) Enqueue(topic string, data []byte) error {
	fmt.Printf("SQS SEND to %s: %s\n", topic, data)
	return nil
}
func (q *SQSQueue) Dequeue(topic string) ([]byte, error) { return []byte("msg"), nil }

// Concrete products for GCP
type GCSStorage struct{ bucket string }
type PubSubQueue struct{ project string }

func (g *GCSStorage) Put(key string, data []byte) error {
	fmt.Printf("GCS PUT gs://%s/%s\n", g.bucket, key)
	return nil
}
func (g *GCSStorage) Get(key string) ([]byte, error) { return []byte("gcs-data"), nil }
func (p *PubSubQueue) Enqueue(topic string, data []byte) error {
	fmt.Printf("PubSub PUBLISH to %s\n", topic)
	return nil
}
func (p *PubSubQueue) Dequeue(topic string) ([]byte, error) { return []byte("msg"), nil }

// Concrete factories
type AWSFactory struct{ Region string }
type GCPFactory struct{ Project string }

func (a *AWSFactory) NewStorage() BlobStorage { return &S3Storage{bucket: "my-bucket"} }
func (a *AWSFactory) NewQueue() MessageQueue  { return &SQSQueue{region: a.Region} }
func (g *GCPFactory) NewStorage() BlobStorage { return &GCSStorage{bucket: "my-bucket"} }
func (g *GCPFactory) NewQueue() MessageQueue  { return &PubSubQueue{project: g.Project} }

// Application using abstract factory — zero cloud-specific code here.
type DataPipeline struct {
	storage BlobStorage
	queue   MessageQueue
}

func NewDataPipeline(factory InfraFactory) *DataPipeline {
	return &DataPipeline{
		storage: factory.NewStorage(),
		queue:   factory.NewQueue(),
	}
}

func (p *DataPipeline) Process(key string, data []byte) error {
	if err := p.storage.Put(key, data); err != nil {
		return fmt.Errorf("store: %w", err)
	}
	if err := p.queue.Enqueue("processed", data); err != nil {
		return fmt.Errorf("enqueue: %w", err)
	}
	return nil
}

// ─────────────────────────────────────────────────────────────────────────────
// DEMO
// ─────────────────────────────────────────────────────────────────────────────

func FactoryDemo() {
	// Simple factory
	n, _ := NewNotifier(Email, map[string]string{"smtp_host": "smtp.gmail.com"})
	_ = n.Send("user@example.com", "Hello!")

	// Factory method — swap in a NullLogger for tests
	app := NewApplication(&NullLoggerFactory{})
	app.Run() // silent in test

	app2 := NewApplication(&ConsoleLoggerFactory{})
	app2.Run() // prints to console in prod

	// Abstract factory — switch cloud by changing one line
	pipeline := NewDataPipeline(&AWSFactory{Region: "us-east-1"})
	_ = pipeline.Process("data/file.json", []byte(`{"key":"value"}`))

	gcpPipeline := NewDataPipeline(&GCPFactory{Project: "my-project"})
	_ = gcpPipeline.Process("data/file.json", []byte(`{"key":"value"}`))

	_ = errors.New("") // avoid unused import
}

// =============================================================================
// TRADEOFFS
// =============================================================================
//
// SIMPLE FACTORY:
//   ✅ Easy to understand
//   ✅ Centralized object creation
//   ❌ Adding a new type requires modifying the factory (open/closed violation)
//   USE WHEN: few types, unlikely to change
//
// FACTORY METHOD:
//   ✅ Extensible — add new factories without touching existing code
//   ✅ Swappable in tests (inject NullLoggerFactory)
//   ❌ More types/interfaces to maintain
//   USE WHEN: creation logic varies, or you want to inject creation strategy
//
// ABSTRACT FACTORY:
//   ✅ Enforces consistency within a family (can't mix AWS storage with GCP queue)
//   ✅ Swap entire infrastructure with one line
//   ❌ Hard to add a new product to the family (change all concrete factories)
//   USE WHEN: you have product families that must stay consistent (cloud, OS, theme)
//
// REAL-WORLD GO:
//   - database/sql.Open (simple factory — string selects driver)
//   - http.NewRequest (factory function)
//   - os.Open vs os.Create (factory functions for different modes)
//   - testing.T.TempDir() (factory for temp dirs scoped to test)
// =============================================================================
