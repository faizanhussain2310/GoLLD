// =============================================================================
// BEHAVIORAL PATTERN 1: STRATEGY
// =============================================================================
//
// CLASSIC DEFINITION (GoF):
//   Define a family of algorithms, encapsulate each one, and make them
//   interchangeable. Strategy lets the algorithm vary independently from
//   the clients that use it.
//
// GO ADAPTATION:
//   This is where Go SIMPLIFIES the pattern dramatically.
//   In Java, you need a Strategy interface + a concrete class for each algorithm.
//   In Go, IF the algorithm is a single function, you just use a FUNCTION TYPE.
//   If it needs multiple methods or state, you use an interface.
//
// IS IT DIFFERENT FROM CLASSIC?
//   The function-type version is unique to Go (and functional languages).
//   The interface version is the same as classic but without the abstract class.
//
// =============================================================================

package behavioral

import (
	"fmt"
	"math"
	"sort"
)

// =============================================================================
// APPROACH A: FUNCTION TYPE (Go-specific — when strategy = single func)
// =============================================================================

// SortStrategy is just a function type. Any func matching this signature
// IS a sort strategy — no interface definition, no struct wrapper.
type SortStrategy func(data []int)

// Context that uses the strategy
type Sorter struct {
	strategy SortStrategy
}

func NewSorter(strategy SortStrategy) *Sorter {
	return &Sorter{strategy: strategy}
}

func (s *Sorter) SetStrategy(strategy SortStrategy) {
	s.strategy = strategy
}

func (s *Sorter) Sort(data []int) {
	s.strategy(data)
}

// Concrete strategies — just functions
func BubbleSort(data []int) {
	n := len(data)
	for i := 0; i < n-1; i++ {
		for j := 0; j < n-i-1; j++ {
			if data[j] > data[j+1] {
				data[j], data[j+1] = data[j+1], data[j]
			}
		}
	}
	fmt.Println("sorted with bubble sort")
}

func QuickSort(data []int) {
	sort.Ints(data) // using stdlib for demo
	fmt.Println("sorted with quick sort")
}

func MergeSort(data []int) {
	sort.Stable(sort.IntSlice(data)) // stable sort variant
	fmt.Println("sorted with merge sort")
}

// =============================================================================
// APPROACH B: INTERFACE (when strategy has multiple methods or needs state)
// =============================================================================

// PricingStrategy determines the final price of an item.
// It has one method but we'll use an interface to show both approaches.
type PricingStrategy interface {
	Calculate(basePrice float64) float64
	Name() string
}

// Concrete strategies
type RegularPricing struct{}

func (p *RegularPricing) Calculate(base float64) float64 { return base }
func (p *RegularPricing) Name() string                   { return "Regular" }

type MemberPricing struct{ DiscountPct float64 }

func (p *MemberPricing) Calculate(base float64) float64 {
	return base * (1 - p.DiscountPct/100)
}
func (p *MemberPricing) Name() string { return fmt.Sprintf("Member %.0f%% off", p.DiscountPct) }

type BlackFridayPricing struct {
	DiscountPct float64
	MinAmount   float64 // no discount below this
}

func (p *BlackFridayPricing) Calculate(base float64) float64 {
	if base < p.MinAmount {
		return base
	}
	return base * (1 - p.DiscountPct/100)
}
func (p *BlackFridayPricing) Name() string {
	return fmt.Sprintf("BlackFriday %.0f%% off (min $%.2f)", p.DiscountPct, p.MinAmount)
}

type TieredPricing struct {
	Tiers []PriceTier // sorted by min quantity
}

type PriceTier struct {
	MinQty   int
	Discount float64 // percent
}

func (p *TieredPricing) Calculate(base float64) float64 {
	// Simplified: no qty context here — just apply tiers by price
	return base // in real code, would use qty parameter
}
func (p *TieredPricing) Name() string { return "Tiered" }

// ShoppingCart uses a PricingStrategy
type ShoppingCart struct {
	items    []CartItem
	strategy PricingStrategy
}

type CartItem struct {
	Name  string
	Price float64
	Qty   int
}

func NewShoppingCart(strategy PricingStrategy) *ShoppingCart {
	return &ShoppingCart{strategy: strategy}
}

func (c *ShoppingCart) SetStrategy(s PricingStrategy) {
	c.strategy = s
}

func (c *ShoppingCart) Add(item CartItem) {
	c.items = append(c.items, item)
}

func (c *ShoppingCart) Total() float64 {
	var total float64
	for _, item := range c.items {
		lineTotal := item.Price * float64(item.Qty)
		total += c.strategy.Calculate(lineTotal)
	}
	return math.Round(total*100) / 100
}

func (c *ShoppingCart) PrintReceipt() {
	fmt.Printf("=== Receipt (strategy: %s) ===\n", c.strategy.Name())
	for _, item := range c.items {
		base := item.Price * float64(item.Qty)
		final := c.strategy.Calculate(base)
		fmt.Printf("  %-20s %d x $%.2f → $%.2f\n", item.Name, item.Qty, item.Price, final)
	}
	fmt.Printf("  Total: $%.2f\n", c.Total())
}

// =============================================================================
// DEMO
// =============================================================================

func StrategyDemo() {
	// Function-type strategy
	data := []int{5, 3, 8, 1, 9, 2}
	sorter := NewSorter(BubbleSort)
	sorter.Sort(data)
	fmt.Println("sorted:", data)

	data = []int{5, 3, 8, 1, 9, 2}
	sorter.SetStrategy(QuickSort) // swap strategy at runtime
	sorter.Sort(data)
	fmt.Println("sorted:", data)

	// Interface strategy
	cart := NewShoppingCart(&RegularPricing{})
	cart.Add(CartItem{Name: "Go Keyboard", Price: 199.99, Qty: 1})
	cart.Add(CartItem{Name: "Go Book", Price: 49.99, Qty: 2})
	cart.PrintReceipt()

	// Swap to member pricing — same cart, same items, different calculation
	cart.SetStrategy(&MemberPricing{DiscountPct: 10})
	cart.PrintReceipt()

	// Black Friday
	cart.SetStrategy(&BlackFridayPricing{DiscountPct: 30, MinAmount: 100})
	cart.PrintReceipt()
}

// =============================================================================
// TRADEOFFS
// =============================================================================
//
// WHEN TO USE:
//   - Multiple algorithms for the same operation (sort, price, route, compress).
//   - Algorithm needs to vary at runtime (user selects strategy).
//   - Eliminate large if-else / switch blocks that pick behavior.
//   - A/B testing: swap strategy for different user groups.
//
// WHEN NOT TO USE:
//   - ❌ Only one algorithm — strategy adds indirection for no benefit.
//   - ❌ Strategies need access to private fields of the context — tight coupling
//       defeats the purpose. Pass data as parameters instead.
//
// PITFALLS:
//   - Clients must be aware of strategy differences to choose correctly.
//   - Proliferation of tiny strategy types/functions if taken too far.
//   - Strategy with state can be tricky in concurrent contexts — either make
//     strategies stateless or protect shared state with a mutex.
//
// FUNCTION TYPE vs INTERFACE:
//   Use a function type when:
//     - Strategy is a single operation (one method)
//     - Strategy has no state
//     - You want to pass lambdas / closures inline
//   Use an interface when:
//     - Strategy has multiple related operations
//     - Strategy carries configuration state (DiscountPct)
//     - You want named strategies that can be logged/reflected upon
//
// REAL-WORLD GO:
//   - sort.Interface — Strategy for comparison (Len, Less, Swap)
//   - http.RoundTripper — Strategy for making HTTP requests
//   - encoding.TextMarshaler / json.Marshaler — Strategy for serialization
//   - crypto.Hash — Strategy for hashing
//   - sql.Driver — Strategy for database access
//   - testing.TB.Helper() — not exactly, but the pattern of injecting behavior
// =============================================================================
