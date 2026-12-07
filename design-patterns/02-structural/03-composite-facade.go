// =============================================================================
// STRUCTURAL PATTERN 4: COMPOSITE
// STRUCTURAL PATTERN 5: FACADE
// =============================================================================
//
// COMPOSITE:
//   Classic: Compose objects into tree structures to represent part-whole
//   hierarchies. Clients treat individual objects and compositions uniformly.
//
//   Go adaptation: A struct that implements the same interface as its children
//   and holds a slice of those children. No base class — just the interface.
//
// FACADE:
//   Classic: Provide a simple interface to a complex subsystem.
//
//   Go adaptation: A struct with methods that coordinate calls to multiple
//   sub-systems. Nothing tricky — Go makes this trivially easy.
//
// =============================================================================

package structural

import (
	"fmt"
	"strings"
)

// =============================================================================
// COMPOSITE
// =============================================================================

// ─────────────────────────────────────────────────────────────────────────────
// Example: File system (classic composite example)
// ─────────────────────────────────────────────────────────────────────────────

// Component — the uniform interface
type FileSystemNode interface {
	Name() string
	Size() int64
	Print(indent string)
}

// Leaf — a file (no children)
type File struct {
	name string
	size int64
}

func NewFile(name string, size int64) *File { return &File{name: name, size: size} }
func (f *File) Name() string                { return f.name }
func (f *File) Size() int64                 { return f.size }
func (f *File) Print(indent string) {
	fmt.Printf("%s📄 %s (%d bytes)\n", indent, f.name, f.size)
}

// Composite — a directory (has children)
type Directory struct {
	name     string
	children []FileSystemNode
}

func NewDirectory(name string) *Directory { return &Directory{name: name} }
func (d *Directory) Name() string         { return d.name }
func (d *Directory) Add(node FileSystemNode) {
	d.children = append(d.children, node)
}
func (d *Directory) Size() int64 {
	var total int64
	for _, child := range d.children {
		total += child.Size()
	}
	return total
}
func (d *Directory) Print(indent string) {
	fmt.Printf("%s📁 %s/ (%d bytes total)\n", indent, d.name, d.Size())
	for _, child := range d.children {
		child.Print(indent + "  ")
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// Example 2: UI Component tree
// ─────────────────────────────────────────────────────────────────────────────

type UIComponent interface {
	Render() string
	Add(UIComponent)
}

type TextLabel struct{ text string }

func (t *TextLabel) Render() string    { return fmt.Sprintf("<label>%s</label>", t.text) }
func (t *TextLabel) Add(_ UIComponent) {} // leaf — ignore

type Button struct{ label string }

func (b *Button) Render() string    { return fmt.Sprintf("<button>%s</button>", b.label) }
func (b *Button) Add(_ UIComponent) {}

type Panel struct {
	id       string
	children []UIComponent
}

func (p *Panel) Add(c UIComponent) { p.children = append(p.children, c) }
func (p *Panel) Render() string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("<div id=%q>", p.id))
	for _, c := range p.children {
		sb.WriteString(c.Render())
	}
	sb.WriteString("</div>")
	return sb.String()
}

func CompositeDemo() {
	// Build a tree
	root := NewDirectory("project")
	src := NewDirectory("src")
	src.Add(NewFile("main.go", 1024))
	src.Add(NewFile("server.go", 2048))

	tests := NewDirectory("tests")
	tests.Add(NewFile("server_test.go", 512))

	root.Add(src)
	root.Add(tests)
	root.Add(NewFile("go.mod", 128))
	root.Add(NewFile("README.md", 4096))

	// Treat root and individual files uniformly
	root.Print("")
	fmt.Printf("Total project size: %d bytes\n", root.Size())

	// UI composite
	form := &Panel{id: "login-form"}
	form.Add(&TextLabel{text: "Username:"})
	form.Add(&Button{label: "Login"})
	inner := &Panel{id: "inner"}
	inner.Add(&TextLabel{text: "Password:"})
	form.Add(inner)
	fmt.Println(form.Render())
}

// =============================================================================
// TRADEOFFS — COMPOSITE
// =============================================================================
//
// WHEN TO USE:
//   - Naturally hierarchical data: file systems, org charts, UI trees, ASTs,
//     HTML DOM, configuration hierarchies, expression trees.
//   - You want client code to be oblivious to whether it's working with
//     a leaf or a whole subtree.
//
// WHEN NOT TO USE:
//   - ❌ Flat data — adding composite complexity for non-hierarchical data is overkill.
//   - ❌ When leaf and composite have very different behaviors — the shared
//       interface becomes a lie (leaves stub out Add(), which is weird).
//
// PITFALLS:
//   - The Leaf implementing Add() as a no-op is a design smell.
//     Alternative: split into two interfaces — Node (name, size) and Container (add).
//   - Circular references in the tree → infinite recursion in Size() / Print().
//     Track visited nodes if necessary.
//
// REAL-WORLD GO:
//   - net/http/fs.Dir — composite over the OS file system
//   - encoding/xml — tree of Elements
//   - html/template — template trees
//   - go/ast — AST nodes are composite (BlockStmt contains []Stmt)

// =============================================================================
// FACADE
// =============================================================================

// ─────────────────────────────────────────────────────────────────────────────
// Example: Order placement subsystem
// Complex: involves inventory, payment, email, shipping — all independent.
// Facade: single PlaceOrder call hides all of it.
// ─────────────────────────────────────────────────────────────────────────────

// Sub-systems (complex, many methods each)
type InventoryService struct{}

func (s *InventoryService) CheckStock(productID string, qty int) bool {
	fmt.Printf("Inventory: checking stock for %s x%d\n", productID, qty)
	return qty < 100 // simplified: anything < 100 is in stock
}
func (s *InventoryService) Reserve(productID string, qty int) error {
	fmt.Printf("Inventory: reserving %s x%d\n", productID, qty)
	return nil
}
func (s *InventoryService) Release(productID string, qty int) {
	fmt.Printf("Inventory: releasing %s x%d\n", productID, qty)
}

type PaymentService struct{}

func (s *PaymentService) Charge(userID string, amount float64) (string, error) {
	fmt.Printf("Payment: charging user %s $%.2f\n", userID, amount)
	return "txn-" + userID, nil
}
func (s *PaymentService) Refund(txnID string) error {
	fmt.Printf("Payment: refunding txn %s\n", txnID)
	return nil
}

type EmailService struct{}

func (s *EmailService) SendConfirmation(userID, orderID string) {
	fmt.Printf("Email: sending order confirmation to %s for order %s\n", userID, orderID)
}
func (s *EmailService) SendFailure(userID string) {
	fmt.Printf("Email: sending failure notification to %s\n", userID)
}

type ShippingService struct{}

func (s *ShippingService) Schedule(orderID, address string) string {
	label := "ship-" + orderID
	fmt.Printf("Shipping: scheduled %s to %s\n", label, address)
	return label
}

// ─── The Facade ──────────────────────────────────────────────────────────────

type OrderRequest struct {
	UserID    string
	ProductID string
	Qty       int
	Amount    float64
	Address   string
}

type OrderResult struct {
	OrderID       string
	TransactionID string
	ShippingLabel string
}

// OrderFacade hides the complexity of coordinating 4 sub-systems.
type OrderFacade struct {
	inventory *InventoryService
	payment   *PaymentService
	email     *EmailService
	shipping  *ShippingService
}

func NewOrderFacade() *OrderFacade {
	return &OrderFacade{
		inventory: &InventoryService{},
		payment:   &PaymentService{},
		email:     &EmailService{},
		shipping:  &ShippingService{},
	}
}

// PlaceOrder is the single entry point. The caller knows nothing about the 4 sub-systems.
func (f *OrderFacade) PlaceOrder(req OrderRequest) (*OrderResult, error) {
	orderID := fmt.Sprintf("order-%s-%s", req.UserID, req.ProductID)

	// Step 1: check inventory
	if !f.inventory.CheckStock(req.ProductID, req.Qty) {
		f.email.SendFailure(req.UserID)
		return nil, fmt.Errorf("product %s out of stock", req.ProductID)
	}

	// Step 2: reserve inventory
	if err := f.inventory.Reserve(req.ProductID, req.Qty); err != nil {
		return nil, fmt.Errorf("reserve: %w", err)
	}

	// Step 3: charge payment
	txnID, err := f.payment.Charge(req.UserID, req.Amount)
	if err != nil {
		f.inventory.Release(req.ProductID, req.Qty)
		f.email.SendFailure(req.UserID)
		return nil, fmt.Errorf("charge: %w", err)
	}

	// Step 4: schedule shipping
	label := f.shipping.Schedule(orderID, req.Address)

	// Step 5: send confirmation
	f.email.SendConfirmation(req.UserID, orderID)

	return &OrderResult{
		OrderID:       orderID,
		TransactionID: txnID,
		ShippingLabel: label,
	}, nil
}

func FacadeDemo() {
	facade := NewOrderFacade()

	result, err := facade.PlaceOrder(OrderRequest{
		UserID:    "user-123",
		ProductID: "prod-456",
		Qty:       2,
		Amount:    49.99,
		Address:   "123 Main St, Springfield",
	})

	if err != nil {
		fmt.Println("order failed:", err)
		return
	}
	fmt.Printf("Order placed: %+v\n", result)
}

// =============================================================================
// TRADEOFFS — FACADE
// =============================================================================
//
// WHEN TO USE:
//   - Provide a simple API over a complex subsystem.
//   - Isolate clients from implementation details.
//   - Gradual migration: facade over legacy code while you rewrite beneath it.
//   - "Anti-corruption layer" in DDD — translate between domain models.
//
// WHEN NOT TO USE:
//   - ❌ When clients need fine-grained access to the subsystem — the facade
//       becomes a bottleneck and callers end up bypassing it.
//   - ❌ When the facade becomes a "God Object" — doing everything.
//       A facade should coordinate, not contain business logic.
//
// PITFALLS:
//   - Facade that leaks subsystem types in its API — defeats the purpose.
//   - Facade that can't be tested without all subsystems running.
//     Fix: accept interfaces for each sub-system so you can mock them in tests.
//
// REAL-WORLD GO:
//   - net/http.ListenAndServe — facade over listener, server, mux, handler dispatch
//   - os.Create — facade over syscall.Open with specific flags
//   - log.Printf — facade over log.Default().Printf
//   - Most "service" structs in layered architectures are facades
// =============================================================================
