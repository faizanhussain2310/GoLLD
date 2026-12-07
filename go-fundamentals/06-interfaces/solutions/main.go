// Solutions: Topic 06 — Interfaces
// Run: cd go-fundamentals && go run ./06-interfaces/solutions/
package main

import (
	"fmt"
	"math"
	"time"
)

// --- Solution 1: Shape hierarchy ---

type Shape interface {
	Area() float64
	Perimeter() float64
}

type Circle struct{ Radius float64 }
type Rectangle struct{ Width, Height float64 }
type Triangle struct{ A, B, C float64 } // three side lengths

func (c Circle) Area() float64      { return math.Pi * c.Radius * c.Radius }
func (c Circle) Perimeter() float64 { return 2 * math.Pi * c.Radius }

func (r Rectangle) Area() float64      { return r.Width * r.Height }
func (r Rectangle) Perimeter() float64 { return 2 * (r.Width + r.Height) }

// Heron's formula for triangle area
func (t Triangle) Area() float64 {
	s := (t.A + t.B + t.C) / 2
	return math.Sqrt(s * (s - t.A) * (s - t.B) * (s - t.C))
}
func (t Triangle) Perimeter() float64 { return t.A + t.B + t.C }

func printShapeInfo(s Shape) {
	fmt.Printf("  %-20T area=%.2f perimeter=%.2f\n", s, s.Area(), s.Perimeter())
}

func totalArea(shapes []Shape) float64 {
	var total float64
	for _, s := range shapes {
		total += s.Area()
	}
	return total
}

// --- Solution 2: Logger interface ---

type Logger interface {
	Info(msg string)
	Error(msg string)
	WithPrefix(prefix string) Logger
}

type ConsoleLogger struct {
	prefix string
}

func (l *ConsoleLogger) Info(msg string) {
	fmt.Printf("[%s] INFO  %s %s\n", time.Now().Format("15:04:05"), l.prefix, msg)
}

func (l *ConsoleLogger) Error(msg string) {
	fmt.Printf("[%s] ERROR %s %s\n", time.Now().Format("15:04:05"), l.prefix, msg)
}

func (l *ConsoleLogger) WithPrefix(prefix string) Logger {
	return &ConsoleLogger{prefix: l.prefix + prefix}
}

type SilentLogger struct{}

func (s *SilentLogger) Info(msg string)              {} // no-op
func (s *SilentLogger) Error(msg string)             {} // no-op
func (s *SilentLogger) WithPrefix(p string) Logger   { return s }

func runTask(name string, l Logger) {
	l.Info("starting task: " + name)
	// ... work happens ...
	l.Info("finished task: " + name)
}

// --- Solution 3: describe with type switch ---

func describe(i interface{}) string {
	switch v := i.(type) {
	case nil:
		return "nil value"
	case int:
		even := v%2 == 0
		return fmt.Sprintf("integer: %d, even: %v", v, even)
	case string:
		return fmt.Sprintf("string: %q, length: %d", v, len(v))
	case bool:
		return fmt.Sprintf("bool: %v", v)
	case []int:
		return fmt.Sprintf("int slice of length %d", len(v))
	case error:
		return fmt.Sprintf("error: %s", v.Error())
	default:
		return fmt.Sprintf("unknown: %T", v)
	}
}

func main() {
	// Solution 1
	fmt.Println("=== Solution 1: Shapes ===")
	shapes := []Shape{
		Circle{Radius: 5},
		Rectangle{Width: 4, Height: 6},
		Triangle{A: 3, B: 4, C: 5},
	}
	for _, s := range shapes {
		printShapeInfo(s)
	}
	fmt.Printf("  total area = %.2f\n", totalArea(shapes))

	// Solution 2
	fmt.Println("\n=== Solution 2: Logger ===")
	console := &ConsoleLogger{prefix: "[app]"}
	runTask("database-migration", console)
	runTask("silent-task", &SilentLogger{}) // no output

	// Solution 3
	fmt.Println("\n=== Solution 3: describe ===")
	values := []interface{}{42, "hello", true, []int{1, 2, 3}, fmt.Errorf("oops"), nil, 3.14}
	for _, v := range values {
		fmt.Println(" ", describe(v))
	}
}
