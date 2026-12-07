# Assignments — Topic 01: Project Structure

Attempt each exercise yourself before checking `solutions/`.

---

## Assignment 1: Create a `stringutil` package

**Spec:**
- Create a new directory `01-project-structure/stringutil/`
- In it, write `strings.go` with `package stringutil`
- Implement:
  - `Reverse(s string) string` — reverses a string
  - `IsPalindrome(s string) bool` — returns true if the string reads the same forwards and backwards
- Import and call both functions from `main.go`

**Skill practiced:** Creating packages, import paths, using multiple packages.

**Hint:** The import path for your new package will be `github.com/faizanhussain2310/go-fundamentals/01-project-structure/stringutil`. Look at how `mathutil` is imported in `main.go`.

---

## Assignment 2: Explore `internal/` visibility

**Spec:**
- Create `01-project-structure/internal/secret/secret.go`
- In it, define `package secret` with an exported function `GetKey() string` that returns `"super-secret-key"`
- Import and call `GetKey()` from `main.go` in `01-project-structure/` — this should work fine
- Now try to import `internal/secret` from a file in `02-variables-types/` (outside the `01-project-structure/` subtree)
- Observe the compiler error and write a comment explaining what it says

**Skill practiced:** Understanding `internal/` directory rule — code outside the parent of `internal/` cannot import it.

**Hint:** The `internal/` rule is enforced by the Go compiler. You do not need a config — just put the directory there.

---

## Assignment 3: Trace the import path

**Spec:**
- Without changing any code, answer these questions in a comment in `main.go`:
  1. What is the module name? (check `go.mod`)
  2. What is the full import path of the `mathutil` package?
  3. If you added a new package at `01-project-structure/geometry/shapes.go`, what would its import path be?
  4. Why does `package main` have to be in the file that contains `func main()`?

**Skill practiced:** Mental model of modules, packages, and import paths.

**Hint:** Re-read the comments at the top of this `main.go` file.
