// Topic 07: Embedding — Go's answer to inheritance
//
// KEY CONCEPTS:
//   - Embedding a struct inside another: method and field promotion
//   - Embedding IS NOT inheritance — it's composition
//   - Named field vs embedded field: the difference
//   - Overriding promoted methods
//   - Embedding interfaces inside structs (powerful for partial implementation)
//   - Embedding interfaces inside interfaces (composition)
//
// EMBEDDING vs INHERITANCE:
//   In Java/C#, "class Dog extends Animal" creates an is-a relationship.
//   In Go, "type Dog struct { Animal }" promotes Animal's methods to Dog.
//   Dog HAS an Animal (has-a), not IS an Animal.
//   But practically, you get all of Animal's methods on Dog — very similar.
//   The difference: Go does NOT have an implicit type hierarchy.
//   A Dog does not automatically satisfy an interface that Animal satisfies
//   unless Dog itself has those methods (via promotion, it does).
//
// HOW TO RUN:
//   cd go-fundamentals && go run ./07-embedding/
package main

import "fmt"

func main() {
	// --- Section: Basic Struct Embedding ---
	fmt.Println("=== Basic Struct Embedding ===")

	dog := Dog{
		Animal: Animal{Name: "Rex", Sound: "Woof"},
		Breed:  "Labrador",
	}

	// Promoted methods — you can call Animal's methods directly on Dog
	dog.Speak()         // calls Animal.Speak()
	fmt.Println("Breed:", dog.Breed)
	fmt.Println("Name (promoted field):", dog.Name) // dog.Animal.Name promoted to dog.Name
	fmt.Println("Name (explicit):", dog.Animal.Name) // both work

	// --- Section: Named Field vs Embedded ---
	fmt.Println("\n=== Named Field vs Embedded ===")

	// WithNamedField has Animal as a NAMED field — no promotion
	withNamed := WithNamedField{
		animal: Animal{Name: "Cat", Sound: "Meow"},
	}
	// withNamed.Speak() // COMPILE ERROR: Speak not promoted
	withNamed.animal.Speak() // must access through field name

	// WithEmbedded has Animal EMBEDDED — Speak is promoted
	withEmbedded := WithEmbedded{
		Animal: Animal{Name: "Bird", Sound: "Tweet"},
	}
	withEmbedded.Speak() // promoted — works directly

	// --- Section: Overriding Promoted Methods ---
	fmt.Println("\n=== Overriding Promoted Methods ===")

	cat := Cat{
		Animal: Animal{Name: "Whiskers", Sound: "Meow"},
		Indoor: true,
	}

	// Cat overrides Speak — the Cat version runs
	cat.Speak() // "Whiskers says: (purring softly) Meow"

	// You can still call the promoted Animal.Speak explicitly
	cat.Animal.Speak() // "Whiskers says: Meow"

	// --- Section: Multi-level Embedding ---
	fmt.Println("\n=== Multi-level Embedding ===")

	guide := GuideDog{
		Dog:     Dog{Animal: Animal{Name: "Buddy", Sound: "Woof"}, Breed: "Golden"},
		Handler: "John",
	}
	guide.Speak()  // promoted from Dog (which got it from Animal)
	fmt.Println("Handler:", guide.Handler)
	fmt.Println("Breed (promoted from Dog):", guide.Breed) // promoted through Dog

	// --- Section: Embedding for Code Reuse ---
	fmt.Println("\n=== Embedding for Code Reuse (BaseLogger pattern) ===")

	fileLogger := &FileLogger{
		BaseLogger: BaseLogger{Prefix: "[FILE]"},
		Filename:   "app.log",
	}
	fileLogger.Log("application started")
	fileLogger.Log("user logged in")

	netLogger := &NetworkLogger{
		BaseLogger: BaseLogger{Prefix: "[NET]"},
		Endpoint:   "http://logs.example.com",
	}
	netLogger.Log("connected to server")

	// --- Section: Embedding Interfaces in Structs ---
	fmt.Println("\n=== Embedding Interfaces in Structs ===")

	// Embed an interface in a struct to create a "partial implementation" or "decorator".
	// This is extremely useful for test doubles and middleware.

	// ReadLogger wraps any Reader and logs each read.
	base := &StringReader{data: "hello world"}
	logged := &ReadLogger{
		Reader: base,
		prefix: "READ",
	}
	data, _ := logged.Read(5)
	fmt.Println("Read result:", string(data))

	// --- Section: Embedding Interfaces in Interfaces ---
	fmt.Println("\n=== Embedding Interfaces in Interfaces ===")

	// ReadWriteCloser embeds Reader, Writer, Closer
	// A type must implement all three to satisfy ReadWriteCloser.
	var rwc ReadWriteCloser = &MockRWC{}
	rwc.Write([]byte("data"))
	buf, _ := rwc.Read(4)
	fmt.Println("MockRWC read:", string(buf))
	rwc.Close()
}

// --- Section: Type Definitions ---

// Animal is the base struct that gets embedded.
type Animal struct {
	Name  string
	Sound string
}

// Speak is a method on Animal that will be promoted to embedding types.
func (a *Animal) Speak() {
	fmt.Printf("%s says: %s\n", a.Name, a.Sound)
}

// Describe is another promotable method.
func (a *Animal) Describe() string {
	return fmt.Sprintf("I am %s", a.Name)
}

// Dog embeds Animal — gets Speak and Describe promoted.
// Dog has-a Animal (composition), not is-a Animal (inheritance).
type Dog struct {
	Animal        // embedded — no field name
	Breed  string
}

// Cat embeds Animal AND overrides Speak.
type Cat struct {
	Animal
	Indoor bool
}

// Speak overrides the promoted Animal.Speak — Cat's version is used instead.
func (c *Cat) Speak() {
	fmt.Printf("%s says: (purring softly) %s\n", c.Name, c.Sound)
}

// GuideDog embeds Dog — promotes Dog's methods (which include Animal's promoted methods).
type GuideDog struct {
	Dog
	Handler string
}

// WithNamedField shows the difference — animal is a named field, NOT embedded.
type WithNamedField struct {
	animal Animal // lowercase + named = not embedded, not promoted
}

// WithEmbedded shows embedding — Animal's methods are promoted.
type WithEmbedded struct {
	Animal // uppercase type name only = embedded
}

// --- Section: Logger embedding for code reuse ---

// BaseLogger provides shared logging logic.
type BaseLogger struct {
	Prefix string
}

// Log is a method on BaseLogger — will be promoted to FileLogger and NetworkLogger.
func (b *BaseLogger) Log(msg string) {
	fmt.Printf("%s %s\n", b.Prefix, msg)
}

// FileLogger embeds BaseLogger and adds file-specific behavior.
type FileLogger struct {
	BaseLogger
	Filename string
}

// NetworkLogger embeds BaseLogger and adds network-specific behavior.
type NetworkLogger struct {
	BaseLogger
	Endpoint string
}

// --- Section: Interface embedding in structs ---

// Reader interface for the decorator example.
type Reader interface {
	Read(n int) ([]byte, error)
}

// Writer interface.
type Writer interface {
	Write(data []byte) error
}

// Closer interface.
type Closer interface {
	Close() error
}

// ReadWriteCloser is composed from three smaller interfaces.
type ReadWriteCloser interface {
	Reader
	Writer
	Closer
}

// StringReader is a simple Reader implementation.
type StringReader struct {
	data string
	pos  int
}

func (s *StringReader) Read(n int) ([]byte, error) {
	if s.pos >= len(s.data) {
		return nil, fmt.Errorf("EOF")
	}
	end := s.pos + n
	if end > len(s.data) {
		end = len(s.data)
	}
	buf := []byte(s.data[s.pos:end])
	s.pos = end
	return buf, nil
}

// ReadLogger wraps any Reader via interface embedding.
// It intercepts Read calls to add logging.
// WHY: This is the Decorator pattern in Go.
type ReadLogger struct {
	Reader // embedded interface — delegates Read to the wrapped Reader
	prefix string
}

// Read overrides the embedded Reader.Read to add logging.
func (rl *ReadLogger) Read(n int) ([]byte, error) {
	data, err := rl.Reader.Read(n) // delegate to the wrapped reader
	fmt.Printf("[%s] read %d bytes\n", rl.prefix, len(data))
	return data, err
}

// MockRWC satisfies ReadWriteCloser — used for testing.
type MockRWC struct {
	buf []byte
}

func (m *MockRWC) Read(n int) ([]byte, error) {
	if len(m.buf) == 0 {
		return nil, fmt.Errorf("empty")
	}
	out := m.buf[:n]
	m.buf = m.buf[n:]
	return out, nil
}

func (m *MockRWC) Write(data []byte) error {
	m.buf = append(m.buf, data...)
	return nil
}

func (m *MockRWC) Close() error {
	fmt.Println("MockRWC closed")
	return nil
}
