# Assignments — Topic 11: Channels

---

## Assignment 1: Producer/Consumer with Buffered Channel

**Spec:**
- Create a buffered channel of capacity 5
- Producer: sends integers 1–20 with a tiny delay (5ms each), then closes the channel
- 3 Consumers: each reads from the channel until it's closed, printing which consumer got which item
- Use `sync.WaitGroup` to wait for all consumers to finish
- At the end, print how many items each consumer processed

Expected behavior: items are distributed roughly evenly (but not necessarily perfectly) among 3 consumers.

**Skill practiced:** Buffered channels, multiple receivers on shared channel, WaitGroup.

**Hint:**
```go
ch := make(chan int, 5)
// start 3 consumers before sending to avoid blocking
// all 3 consumers do: for item := range ch { ... }
// producer sends then closes
```
When a channel is closed, ALL receivers unblock and exit their `range` loop.

---

## Assignment 2: Timeout Wrapper

**Spec:**
- Write `withTimeout(fn func() string, d time.Duration) (string, error)`
  - Runs `fn` in a goroutine
  - Returns the string result if `fn` completes within `d`
  - Returns `("", ErrTimeout)` if `fn` takes too long
- Define `var ErrTimeout = errors.New("operation timed out")`
- Test with:
  - A fast function (10ms) with 50ms timeout → succeeds
  - A slow function (200ms) with 50ms timeout → times out

**Skill practiced:** `select` with `time.After`, channel-based function wrapping.

**Hint:**
```go
resultCh := make(chan string, 1) // buffered! prevents goroutine leak
go func() { resultCh <- fn() }()
select {
case r := <-resultCh: return r, nil
case <-time.After(d):  return "", ErrTimeout
}
```
WHY buffered? If we time out, the goroutine running `fn` is still alive and will try to send when it finishes. A buffered channel lets it send and exit without blocking forever (leak).

---

## Assignment 3: Number Pipeline

**Spec:**
- Build a 3-stage pipeline:
  1. `generate(nums ...int) <-chan int` — emits each number
  2. `filter(in <-chan int, predicate func(int) bool) <-chan int` — passes only matching numbers
  3. `transform(in <-chan int, fn func(int) int) <-chan int` — applies fn to each number
- Chain them: generate(1..10) → filter(even) → transform(square) → print
- Expected output: 4, 16, 36, 64, 100 (squares of even numbers 2,4,6,8,10)
- Bonus: add a `collect(in <-chan int) []int` stage that gathers all results into a slice

**Skill practiced:** Pipeline pattern, directional channels, function parameters for flexibility.

**Hint:** Each stage function takes `<-chan int` (receive-only) and returns `<-chan int`. Inside each function, start a goroutine that reads from the input, processes, sends to output, then closes output when input is exhausted.
