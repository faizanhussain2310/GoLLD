# Assignments — Topic 05: Methods on Structs

---

## Assignment 1: Stack with Justified Receiver Choices

**Spec:**
- Implement a `Stack` for `string` values (not generic — just strings) with:
  - `Push(item string)` — adds to top
  - `Pop() (string, bool)` — removes and returns top; second value is false if empty
  - `Peek() (string, bool)` — returns top without removing
  - `Len() int` — number of items
  - `IsEmpty() bool` — convenience method
- For each method, add a comment: `// receiver: pointer/value because <reason>`
- Demonstrate all methods in main

**Skill practiced:** Choosing receiver types consciously, understanding when mutation requires pointer receiver.

**Hint:** Push modifies the internal slice — it must be a pointer receiver. Peek and Len don't mutate — they *could* be value receivers, but the consistency rule says: since Push is a pointer receiver, all should be.

---

## Assignment 2: BankAccount with Pointer Receiver

**Spec:**
- Define `BankAccount` with `Owner string`, `Balance float64`, `transactions []string`
- Add methods:
  - `Deposit(amount float64) error` — rejects negative amounts
  - `Withdraw(amount float64) error` — rejects overdraft
  - `Statement() string` — returns all transactions as a formatted string
  - `String() string` — satisfies fmt.Stringer: `"Account[Alice]: $1500.00"`
- In main, create a BankAccount (not a pointer), call Deposit and Withdraw, and use `fmt.Println` to print it (should call String() automatically)

**Skill practiced:** Pointer receivers for mutation, fmt.Stringer, multiple methods on one type.

**Hint:** Even though you declare `acc := BankAccount{...}` (not a pointer), Go will auto-dereference when calling pointer receiver methods on an addressable value.

---

## Assignment 3: Temperature Type with Conversions

**Spec:**
- Define `type Celsius float64` and `type Fahrenheit float64`
- Add methods to `Celsius`:
  - `ToFahrenheit() Fahrenheit` — converts to Fahrenheit (F = C*9/5 + 32)
  - `String() string` — e.g., `"100.0°C"`
- Add methods to `Fahrenheit`:
  - `ToCelsius() Celsius`
  - `String() string` — e.g., `"212.0°F"`
- Write a function `printTemp(t fmt.Stringer)` that accepts any type with a `String()` method
- Call it with both Celsius and Fahrenheit values

**Skill practiced:** Methods on type aliases, fmt.Stringer, interface satisfaction.

**Hint:** To use `fmt.Stringer`, import `"fmt"`. The interface is `type Stringer interface { String() string }`.
