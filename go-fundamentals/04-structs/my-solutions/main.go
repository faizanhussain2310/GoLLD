package main

import (
	"fmt"
)

func main() {
	account := BankAccount{Owner: "Faizan", Balance: 50}
	fmt.Println("Account Before Update:", account)

	addInterest(account, 5)
	fmt.Println("Account After Update:", account)
	// Balance will remain 50 even after calling addInterest because the struct is passed by value

	rectangle := Rectangle{
		TopLeft:     Point{X: 0, Y: 0},
		BottomRight: Point{X: 5, Y: 3},
	}
	fmt.Println("Area of Rectangle:", area(rectangle))
	fmt.Println("Perimeter of Rectangle:", perimeter(rectangle))
	fmt.Println("Contains (2,1):", contains(rectangle, Point{2, 1}))
	fmt.Println("Contains (6,1):", contains(rectangle, Point{6, 1}))

	config := loadConfig()
	fmt.Println("Config:", config)

	tests := []struct {
		port  int
		valid bool
	}{
		{80, true},
		{0, false},
		{65535, true},
		{65536, false},
	}
	for _, tc := range tests {
		result := validatePort(tc.port)
		fmt.Printf("validatePort(%d) = %v, expected %v, pass: %v\n",
			tc.port, result, tc.valid, result == tc.valid)
	}
}

type BankAccount struct {
	Owner   string
	Balance float64
}

func addInterest(account BankAccount, rate float64) {
	account.Balance *= (1 + rate)
}

type Point struct {
	X, Y float64
}

type Rectangle struct {
	TopLeft     Point
	BottomRight Point
}

func area(rect Rectangle) float64 {
	length := rect.BottomRight.X - rect.TopLeft.X
	if length < 0 {
		length = -length
	}
	width := rect.BottomRight.Y - rect.TopLeft.Y
	if width < 0 {
		width = -width
	}
	return length * width
}

func perimeter(rect Rectangle) float64 {
	length := rect.BottomRight.X - rect.TopLeft.X
	if length < 0 {
		length = -length
	}
	width := rect.BottomRight.Y - rect.TopLeft.Y
	if width < 0 {
		width = -width
	}
	return 2 * (length + width)
}

func contains(rect Rectangle, point Point) bool {
	return point.X >= rect.TopLeft.X && point.X <= rect.BottomRight.X && point.Y >= rect.TopLeft.Y && point.Y <= rect.BottomRight.Y
}

// The return type (the anonymous struct shape) goes AFTER the function name,
// before the opening brace. The body is separate.
func loadConfig() struct {
	Host    string
	Port    int
	TLS     bool
	MaxConn int
} {
	return struct {
		Host    string
		Port    int
		TLS     bool
		MaxConn int
	}{
		Host:    "localHost",
		Port:    8080,
		TLS:     false,
		MaxConn: 100,
	}
}

func validatePort(port int) bool {
	return port >= 1 && port <= 65535
}
