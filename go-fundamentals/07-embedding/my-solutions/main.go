package main

import (
	"fmt"
)

func main() {
	
	animal := Animal {
		name: "lion",
	}
	
	dog := Dog {
		Animal {
			name: "dog",
		},
	}
	
	cat := Cat {
		Animal {
			name: "cat",
		},
	}
	
	makeNoise(animal)
	makeNoise(dog)
	makeNoise(cat)
	
	policeDog := PoliceDog {
		BadgeNumber: "696969",
		Dog: Dog {
			Animal: Animal {
				name: "police dog",
			},
		},
	}
	
	makeNoise(policeDog)
	//making the Dog Struct Noise
	policeDog.Dog.Animal.Speak()
	
	fileLogger := FileLogger {
		Filename: "log.txt",
		BaseLogger: BaseLogger {
			level: "INFO",
		},
	}
	fileLogger.WriteToFile("This is a log message")
	
	consoleLogger := ConsoleLogger {
		ColorEnabled: true,
		BaseLogger: BaseLogger {
			level: "DEBUG",
		},
	}
	consoleLogger.Print("This is a console log message")
	
	responseRecorder := ResponseRecorder {
		Responder: BasicResponder {},
	}
	responseRecorder.WriteHeader(200)
	responseRecorder.Write("Hello, World!")
	responseRecorder.Header()
	
}

type Animal struct {
	name string
}

type Speaking interface {
	Speak()
}

func (a Animal) Speak() {
	fmt.Printf("%s makes a sound", a.name)
}

type Dog struct {
	Animal
}

func (d Dog) Speak() {
	fmt.Printf("%s barks", d.name)
}

type Cat struct {
	Animal
}

func (c Cat) Speak() {
	fmt.Printf("%s meows", c.name)
}

func makeNoise(a Speaking) {
	a.Speak()
}

type PoliceDog struct {
	BadgeNumber string
	Dog
}

type BaseLogger struct {
	level string
}

func (b BaseLogger) log(msg string) {
	fmt.Printf("[%s] %s", b.level, msg)
}

func (b *BaseLogger) setLevel(level string) {
	b.level = level
}

type FileLogger struct {
	Filename string
	BaseLogger
}

func (f FileLogger) log(msg string) {
	fmt.Printf("[%s] [%s] %s", f.level, f.Filename, msg)
}

func (f FileLogger) WriteToFile(msg string) {
	f.BaseLogger.log(msg)
}

type ConsoleLogger struct {
	ColorEnabled bool
	BaseLogger
}

func (c ConsoleLogger) Print(msg string) {
	c.log(msg)
}

type Responder interface {
    WriteHeader(statusCode int)
    Write(body string)
    Header() map[string]string
}

type BasicResponder struct {
    
}
func (b BasicResponder) WriteHeader(statusCode int) {
    fmt.Println(statusCode)
}

func (b BasicResponder) Write(body string) {
    fmt.Println(body)
}

func (b BasicResponder) Header() map[string]string {
    return nil
}

type ResponseRecorder struct {
	Responder
}

func (r *ResponseRecorder) WriteHeader(statusCode int) {
	fmt.Println("Inside ResponseRecorder")
    r.Responder.WriteHeader(statusCode)
}

func (r *ResponseRecorder) Write(body string) {
	fmt.Println("Inside ResponseRecorder")
    r.Responder.Write(body)
}

func (r *ResponseRecorder) Header() map[string]string {
	fmt.Println("Inside ResponseRecorder")
    return r.Responder.Header()
}
