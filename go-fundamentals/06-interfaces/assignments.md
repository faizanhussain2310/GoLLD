# Assignments — Topic 06: Interfaces

---

## Assignment 1: Shape Hierarchy

**Spec:**
- Define a `Shape` interface with `Area() float64` and `Perimeter() float64`
- Implement three concrete types: `Circle`, `Rectangle`, `Triangle`
  - For Triangle, provide all three side lengths and the height
- Write `printShapeInfo(s Shape)` that prints type name, area, and perimeter
- Write `totalArea(shapes []Shape) float64` that sums all areas
- Create a mixed slice of all three shapes and call both functions

**Skill practiced:** Implicit interface satisfaction, polymorphism, accepting interfaces.

**Hint:** Use `fmt.Sprintf("%T", s)` to get the type name as a string. Use `math.Pi` from `"math"` package.

---

## Assignment 2: Logger Interface

**Spec:**
- Define a `Logger` interface:
  ```go
  type Logger interface {
      Info(msg string)
      Error(msg string)
      WithPrefix(prefix string) Logger
  }
  ```
- Implement `ConsoleLogger` that prints to stdout with timestamp
- Implement `SilentLogger` that does nothing (no-op) — useful for tests
- Write a function `runTask(name string, l Logger)` that logs task start and end
- In main, call `runTask` once with ConsoleLogger and once with SilentLogger

**Skill practiced:** Interface design, multiple implementations, dependency injection pattern.

**Hint:** For `WithPrefix`, `ConsoleLogger` should return a new `ConsoleLogger` with the prefix prepended to every message. Time format: `time.Now().Format("15:04:05")`.

---

## Assignment 3: Type Switch describe()

**Spec:**
- Write `describe(i interface{}) string` (returns a string instead of printing)
- Handle these cases:
  - `int` → `"integer: <n>, even: <bool>"`
  - `string` → `"string: <s>, length: <n>"`
  - `bool` → `"bool: <v>"`
  - `[]int` → `"int slice of length <n>"`
  - `error` → `"error: <msg>"`
  - `nil` → `"nil value"`
  - default → `"unknown: <type>"`
- Test with at least one value of each type

**Skill practiced:** Type switches, empty interface, working with runtime type information.

**Hint:** In a type switch, `case error:` must come BEFORE `case nil:` — otherwise nil errors match the error case. Actually, put `nil` first.
