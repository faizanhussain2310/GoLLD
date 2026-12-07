# Assignments — Topic 07: Embedding

---

## Assignment 1: Animal Hierarchy with Speak Override

**Spec:**
- Define `Animal` struct with `Name string` and a `Speak() string` method returning `"<Name> makes a sound"`
- Embed Animal in `Dog` — override `Speak()` to return `"<Name> barks"`
- Embed Animal in `Cat` — override `Speak()` to return `"<Name> meows"`
- Write a function `makeNoise(a interface{ Speak() string })` that prints the speak result
- Create a `PoliceDog` that embeds `Dog` and adds a `BadgeNumber string` field
- Show that PoliceDog.Speak() is promoted from Dog (not Animal)
- Show that you can still call PoliceDog.Animal.Speak() to reach the original

**Skill practiced:** Method promotion, method override, multi-level embedding.

**Hint:** The function accepts an interface `{ Speak() string }` — this is an anonymous/inline interface. Any type with Speak() satisfies it.

---

## Assignment 2: BaseLogger with Shared Logic

**Spec:**
- Define `BaseLogger` with `level string` field and:
  - `log(msg string)` — prints `"[<level>] <msg>"` (unexported — internal use)
  - `SetLevel(level string)` — updates the level
- Define `FileLogger` embedding BaseLogger, adding `Filename string`
  - Override `log` to print filename too: `"[<level>][<file>] <msg>"`
  - Add `WriteToFile(msg string)` that calls the overridden log
- Define `ConsoleLogger` embedding BaseLogger, adding `ColorEnabled bool`
  - Override nothing — just uses the base log
  - Add `Print(msg string)` that calls the promoted log
- In main: demonstrate that SetLevel changes behavior for both logger types

**Skill practiced:** Shared behavior via embedding, overriding unexported methods.

**Hint:** Since `log` is unexported, you cannot override it the same way as an exported method across packages. Keep everything in `package main` for this exercise.

---

## Assignment 3: ResponseRecorder (Decorator Pattern)

**Spec:**
- Define a `Responder` interface:
  ```go
  type Responder interface {
      WriteHeader(statusCode int)
      Write(body string)
      Header() map[string]string
  }
  ```
- Implement `BasicResponder` that just prints what it does
- Implement `ResponseRecorder` that embeds `Responder` interface and intercepts:
  - `WriteHeader` — records the status code and delegates
  - `Write` — records the body and delegates
  - Add `StatusCode() int` and `Body() string` methods to inspect what was recorded
- In main: create a BasicResponder, wrap it in ResponseRecorder, call WriteHeader and Write, then print what was recorded

**Skill practiced:** Decorator pattern via interface embedding, intercepting delegated calls.

**Hint:** This is exactly how `httptest.ResponseRecorder` works in Go's standard library.
