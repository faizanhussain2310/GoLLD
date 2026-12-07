// Solutions: Topic 04 — Structs
// Run: cd go-fundamentals && go run ./04-structs/solutions/
package main

import "fmt"

// --- Solution 1: BankAccount copy semantics ---

type BankAccount struct {
	Owner   string
	Balance float64
}

// addInterest receives by VALUE — original unchanged.
func addInterestByValue(account BankAccount, rate float64) {
	account.Balance *= (1 + rate) // modifies copy only
}

// addInterestByPointer receives a POINTER — original modified.
func addInterestByPointer(account *BankAccount, rate float64) {
	account.Balance *= (1 + rate)
}

// --- Solution 2: Rectangle with area and perimeter ---

type Point struct {
	X, Y float64
}

type Rectangle struct {
	TopLeft     Point
	BottomRight Point
}

func abs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}

func area(r Rectangle) float64 {
	w := abs(r.BottomRight.X - r.TopLeft.X)
	h := abs(r.BottomRight.Y - r.TopLeft.Y)
	return w * h
}

func perimeter(r Rectangle) float64 {
	w := abs(r.BottomRight.X - r.TopLeft.X)
	h := abs(r.BottomRight.Y - r.TopLeft.Y)
	return 2 * (w + h)
}

func contains(r Rectangle, p Point) bool {
	minX := min(r.TopLeft.X, r.BottomRight.X)
	maxX := max(r.TopLeft.X, r.BottomRight.X)
	minY := min(r.TopLeft.Y, r.BottomRight.Y)
	maxY := max(r.TopLeft.Y, r.BottomRight.Y)
	return p.X >= minX && p.X <= maxX && p.Y >= minY && p.Y <= maxY
}

func min(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}

func max(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}

// --- Solution 3: Anonymous struct + table-driven test ---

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
		Host:    "localhost",
		Port:    8080,
		TLS:     false,
		MaxConn: 100,
	}
}

func validatePort(port int) bool {
	return port >= 1 && port <= 65535
}

func main() {
	// Solution 1
	fmt.Println("=== Solution 1: BankAccount copy semantics ===")
	acc := BankAccount{Owner: "Alice", Balance: 1000.0}
	addInterestByValue(acc, 0.05)
	fmt.Println("after addInterestByValue(5%):", acc.Balance) // still 1000.0

	addInterestByPointer(&acc, 0.05)
	fmt.Println("after addInterestByPointer(5%):", acc.Balance) // 1050.0

	// Solution 2
	fmt.Println("\n=== Solution 2: Rectangle ===")
	rect := Rectangle{TopLeft: Point{0, 0}, BottomRight: Point{5, 3}}
	fmt.Printf("area = %.1f\n", area(rect))           // 15.0
	fmt.Printf("perimeter = %.1f\n", perimeter(rect)) // 16.0
	fmt.Println("contains(2,1):", contains(rect, Point{2, 1})) // true
	fmt.Println("contains(6,1):", contains(rect, Point{6, 1})) // false

	// Solution 3
	fmt.Println("\n=== Solution 3: Anonymous struct + table tests ===")
	cfg := loadConfig()
	fmt.Printf("host=%s port=%d tls=%v maxconn=%d\n", cfg.Host, cfg.Port, cfg.TLS, cfg.MaxConn)

	tests := []struct {
		port  int
		valid bool
	}{
		{80, true},
		{0, false},
		{65535, true},
		{65536, false},
		{443, true},
	}
	for _, tc := range tests {
		result := validatePort(tc.port)
		status := "PASS"
		if result != tc.valid {
			status = "FAIL"
		}
		fmt.Printf("  validatePort(%d) = %v, expected %v → %s\n", tc.port, result, tc.valid, status)
	}
}
