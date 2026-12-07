// =============================================================================
// CREATIONAL PATTERN 4: PROTOTYPE
// =============================================================================
//
// CLASSIC DEFINITION (GoF):
//   Specify the kinds of objects to create using a prototypical instance,
//   and create new objects by copying this prototype.
//
// GO ADAPTATION:
//   In Go, struct assignment copies by value (shallow copy). For a deep copy
//   (pointer fields, slices, maps), you explicitly implement a Clone() method.
//   There is no clone() magic — you write it yourself.
//
//   Go does NOT have a Cloneable interface in stdlib (unlike Java). You define
//   your own Cloner interface if you need polymorphic cloning.
//
// IS IT DIFFERENT FROM CLASSIC?
//   In Java/C++, clone() is often inherited and you have to be careful about
//   shallow vs deep. In Go, struct copy is always explicit — the language
//   forces you to think about it.
//
// =============================================================================

package creational

import "fmt"

// ─────────────────────────────────────────────────────────────────────────────
// Simple prototype — value type
// ─────────────────────────────────────────────────────────────────────────────

// Point is a value type. Assignment = automatic copy. No Clone needed.
type Point struct {
	X, Y float64
}

func PointDemo() {
	p1 := Point{X: 1.0, Y: 2.0}
	p2 := p1 // automatic shallow copy — perfectly fine for value types
	p2.X = 99
	fmt.Println(p1.X, p2.X) // 1, 99 — independent
}

// ─────────────────────────────────────────────────────────────────────────────
// Prototype with reference types — Clone() needed
// ─────────────────────────────────────────────────────────────────────────────

// Cloner is the prototype interface. Implement if you want polymorphic cloning.
type Cloner[T any] interface {
	Clone() T
}

// GameCharacter has reference fields — shallow copy would share slices/maps.
type GameCharacter struct {
	Name   string
	HP     int
	Skills []string       // shared if shallow-copied!
	Stats  map[string]int // shared if shallow-copied!
	Gear   *Equipment     // shared pointer if shallow-copied!
}

type Equipment struct {
	Weapon string
	Armor  string
}

// Clone returns a deep copy of GameCharacter.
func (c *GameCharacter) Clone() *GameCharacter {
	// Copy scalar fields automatically via struct literal.
	clone := &GameCharacter{
		Name: c.Name,
		HP:   c.HP,
	}

	// Deep copy slice — must allocate new backing array.
	if c.Skills != nil {
		clone.Skills = make([]string, len(c.Skills))
		copy(clone.Skills, c.Skills)
	}

	// Deep copy map.
	if c.Stats != nil {
		clone.Stats = make(map[string]int, len(c.Stats))
		for k, v := range c.Stats {
			clone.Stats[k] = v
		}
	}

	// Deep copy pointer — must allocate new struct.
	if c.Gear != nil {
		gearCopy := *c.Gear // dereference and copy the struct
		clone.Gear = &gearCopy
	}

	return clone
}

func PrototypeDemo() {
	base := &GameCharacter{
		Name:   "Warrior",
		HP:     100,
		Skills: []string{"slash", "block"},
		Stats:  map[string]int{"strength": 10, "defense": 8},
		Gear:   &Equipment{Weapon: "sword", Armor: "chainmail"},
	}

	// Clone to create a new character based on the template.
	hero := base.Clone()
	hero.Name = "Sir Galahad"
	hero.Skills = append(hero.Skills, "parry") // only affects hero
	hero.Stats["strength"] = 15                // only affects hero
	hero.Gear.Weapon = "excalibur"             // only affects hero

	fmt.Println("base name:", base.Name)                  // Warrior
	fmt.Println("hero name:", hero.Name)                  // Sir Galahad
	fmt.Println("base skills:", base.Skills)              // [slash block]
	fmt.Println("hero skills:", hero.Skills)              // [slash block parry]
	fmt.Println("base strength:", base.Stats["strength"]) // 10
	fmt.Println("hero strength:", hero.Stats["strength"]) // 15
	fmt.Println("base weapon:", base.Gear.Weapon)         // sword
	fmt.Println("hero weapon:", hero.Gear.Weapon)         // excalibur

	// BUG DEMO: shallow copy would have shared the gear
	shallowCopy := *base                                                      // struct copy — shallow
	shallowCopy.Gear.Weapon = "BROKEN SHARED"                                 // mutates base's gear too!
	fmt.Println("base weapon after shallow copy mutation:", base.Gear.Weapon) // BROKEN SHARED
}

// ─────────────────────────────────────────────────────────────────────────────
// Prototype Registry — manage a library of prototypes
// ─────────────────────────────────────────────────────────────────────────────

type CharacterRegistry struct {
	templates map[string]*GameCharacter
}

func NewCharacterRegistry() *CharacterRegistry {
	return &CharacterRegistry{templates: make(map[string]*GameCharacter)}
}

func (r *CharacterRegistry) Register(name string, c *GameCharacter) {
	r.templates[name] = c
}

// Spawn creates a clone of the named template.
func (r *CharacterRegistry) Spawn(name string) (*GameCharacter, error) {
	t, ok := r.templates[name]
	if !ok {
		return nil, fmt.Errorf("no template named %q", name)
	}
	return t.Clone(), nil
}

// =============================================================================
// TRADEOFFS
// =============================================================================
//
// WHEN TO USE:
//   - Object construction is expensive (parse config, connect, etc.) and you
//     want many similar instances from a template.
//   - Game entities: spawn 1000 enemies from a prototype.
//   - Default config objects: clone and override.
//   - Test fixtures: clone a base test object and tweak per test.
//
// WHEN NOT TO USE:
//   - ❌ If construction is cheap — just call the constructor.
//   - ❌ Objects with non-copyable fields (file handles, locks, channels) —
//     cloning them semantically doesn't make sense.
//   - ❌ Deep object graphs — Clone() becomes complex and fragile.
//
// PITFALLS:
//   - Forgetting to deep-copy slices/maps/pointers — the classic shallow-copy bug.
//   - sync.Mutex must NEVER be copied after first use (go vet will catch this).
//     If your struct has a Mutex, Clone must create a new zero-value Mutex.
//   - Circular references — Clone() recurses infinitely.
//
// REAL-WORLD GO:
//   - context.WithValue, context.WithCancel — functionally clone the parent context
//     with one addition. Immutable parent, new derived context.
//   - bytes.Buffer.Bytes() — return a copy of the buffer (sort of)
//   - No stdlib type implements a Cloner interface — it's user-defined in Go.
//   - encoding/json: Marshal then Unmarshal is a common "clone via serialization"
//     for complex objects (slow but simple).
// =============================================================================
