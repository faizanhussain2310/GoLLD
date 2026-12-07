package main

import (
	"fmt"
	"math"
	"time"
)

func main() {
	circle := Circle {
		Radius: 5,
	}
	rectangle := Rectangle {
		Width: 10,
		Length: 20,
	}
	triangle := Triangle {
		SideA: 3,
		SideB: 4,
		SideC: 5,
		Base: 6,
		Height: 7,
	}
	
	for _, s := range []Shape{&circle, &rectangle, &triangle} {
		printShapeInfo(s)
	}
	
	totalAreaSum := totalArea([]Shape{&circle, &rectangle, &triangle})
	fmt.Printf("Total Area: %.2f\n", totalAreaSum)
	
	describeInterface(12)
	describeInterface(12.24)
	describeInterface("hello")
	
}

type Shape interface {
	Area() float64
	Perimeter() float64
}

type Rectangle struct {
	Width float64
	Length float64
}

type Circle struct {
	Radius float64
}

type Triangle struct {
	SideA, SideB, SideC float64
	Base float64
	Height float64
}

func (r *Rectangle) Area() float64 {
	return r.Length * r.Width
}

func (r *Rectangle) Perimeter() float64 {
	return 2 * (r.Length + r.Width)
}
func (c *Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

func (c *Circle) Perimeter() float64 {
	return 2 * math.Pi * c.Radius
}

func (t *Triangle) Area() float64 {
	return 0.5 * t.Base * t.Height
}

func (t *Triangle) Perimeter() float64 {
	return t.SideA + t.SideB + t.SideC
}

func printShapeInfo(s Shape) {
	fmt.Printf("Shape: %T, Area: %.2f, Perimeter: %.2f", s, s.Area(), s.Perimeter())
}

func totalArea (shapes []Shape) float64 {
	var total float64
	for _, s := range shapes {
		total += s.Area()
	}
	
	return total
}

type Logger interface {
    Info(msg string)
    Error(msg string)
    WithPrefix(prefix string) Logger
}

type ConsoleLogger struct {}
type SilentLogger struct {}

func (cl *ConsoleLogger) Info(msg string) {
	fmt.Printf("Current Time: %s, Message: %s", time.Now().Format("12:12:12"), msg)
}

func (cl *ConsoleLogger) Error(msg string) {
	fmt.Println("ERROR:", msg)
}

func (cl *ConsoleLogger) WithPrefix(prefix string) Logger {
	return &ConsoleLogger{}
}

func (sl *SilentLogger) Info(msg string) {
	
}

func (sl *SilentLogger) Error(msg string) {
	
}

func (sl *SilentLogger) WithPrefix(prefix string) Logger {
	return &SilentLogger{}
}

func runTask(msg string, l Logger) {
	fmt.Printf("Task Started: %T", l)
	// some work happen
	fmt.Printf("Task Ended: %T", l)
}

func describeInterface(i interface{}) {
	switch v := i.(type) {
		case int: 
			fmt.Printf("int: %d", v)
		case string:
			fmt.Printf("string: %s", v)
		case bool: 
			fmt.Printf("bool: %t", v)
		case []int:
			fmt.Printf("[]int: %v", v)
		default:
			fmt.Println("Unknown type")
	}
}