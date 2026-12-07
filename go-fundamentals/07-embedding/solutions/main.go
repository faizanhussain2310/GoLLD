// Solutions: Topic 07 — Embedding
// Run: cd go-fundamentals && go run ./07-embedding/solutions/
package main

import "fmt"

// --- Solution 1: Animal hierarchy with Speak override ---

type Animal struct {
	Name string
}

func (a *Animal) Speak() string {
	return a.Name + " makes a sound"
}

type Dog struct {
	Animal
	BadgeNumber string // for PoliceDog — kept here for simplicity
}

func (d *Dog) Speak() string {
	return d.Name + " barks"
}

type Cat struct {
	Animal
}

func (c *Cat) Speak() string {
	return c.Name + " meows"
}

type PoliceDog struct {
	Dog
	Handler string
}

// PoliceDog does NOT override Speak — it's promoted from Dog.

func makeNoise(a interface{ Speak() string }) {
	fmt.Println(" →", a.Speak())
}

// --- Solution 2: BaseLogger with shared logic ---

type BaseLogger struct {
	level string
}

func (b *BaseLogger) log(msg string) {
	fmt.Printf("[%s] %s\n", b.level, msg)
}

func (b *BaseLogger) SetLevel(level string) {
	b.level = level
}

type FileLogger struct {
	BaseLogger
	Filename string
}

// FileLogger overrides log to add filename context.
func (f *FileLogger) log(msg string) {
	fmt.Printf("[%s][%s] %s\n", f.level, f.Filename, msg)
}

func (f *FileLogger) WriteToFile(msg string) {
	f.log(msg) // calls FileLogger's own log (not promoted BaseLogger.log)
}

type ConsoleLogger struct {
	BaseLogger
	ColorEnabled bool
}

func (c *ConsoleLogger) Print(msg string) {
	c.BaseLogger.log(msg) // calls promoted BaseLogger.log
}

// --- Solution 3: ResponseRecorder decorator ---

type Responder interface {
	WriteHeader(statusCode int)
	Write(body string)
	Header() map[string]string
}

type BasicResponder struct {
	headers map[string]string
}

func NewBasicResponder() *BasicResponder {
	return &BasicResponder{headers: make(map[string]string)}
}

func (b *BasicResponder) WriteHeader(code int)         { fmt.Printf("  [BASIC] WriteHeader(%d)\n", code) }
func (b *BasicResponder) Write(body string)            { fmt.Printf("  [BASIC] Write(%q)\n", body) }
func (b *BasicResponder) Header() map[string]string    { return b.headers }

type ResponseRecorder struct {
	Responder // embedded interface — delegates by default
	code int
	body string
}

func NewResponseRecorder(r Responder) *ResponseRecorder {
	return &ResponseRecorder{Responder: r}
}

// WriteHeader intercepts the call, records the code, then delegates.
func (rr *ResponseRecorder) WriteHeader(code int) {
	rr.code = code
	rr.Responder.WriteHeader(code) // delegate to wrapped Responder
}

// Write intercepts, records the body, then delegates.
func (rr *ResponseRecorder) Write(body string) {
	rr.body = body
	rr.Responder.Write(body)
}

func (rr *ResponseRecorder) StatusCode() int { return rr.code }
func (rr *ResponseRecorder) Body() string    { return rr.body }

func main() {
	// Solution 1
	fmt.Println("=== Solution 1: Animal hierarchy ===")
	dog := &Dog{Animal: Animal{Name: "Rex"}}
	cat := &Cat{Animal: Animal{Name: "Whiskers"}}
	police := &PoliceDog{Dog: Dog{Animal: Animal{Name: "K9"}}, Handler: "Officer Smith"}

	makeNoise(dog)    // Rex barks
	makeNoise(cat)    // Whiskers meows
	makeNoise(police) // K9 barks (promoted from Dog)
	fmt.Println("  direct Animal.Speak:", dog.Animal.Speak()) // Rex makes a sound

	// Solution 2
	fmt.Println("\n=== Solution 2: BaseLogger ===")
	fl := &FileLogger{BaseLogger: BaseLogger{level: "INFO"}, Filename: "app.log"}
	cl := &ConsoleLogger{BaseLogger: BaseLogger{level: "DEBUG"}}

	fl.WriteToFile("server started")
	cl.Print("connecting to database")

	fl.SetLevel("ERROR") // changes level on embedded BaseLogger
	fl.WriteToFile("disk full")

	// Solution 3
	fmt.Println("\n=== Solution 3: ResponseRecorder ===")
	basic := NewBasicResponder()
	recorder := NewResponseRecorder(basic)

	recorder.WriteHeader(200)
	recorder.Write("Hello World")

	fmt.Println("Recorded status:", recorder.StatusCode())
	fmt.Println("Recorded body:  ", recorder.Body())
}
