# Assignments — Topic 10: Goroutines

---

## Assignment 1: Concurrent Greeting with WaitGroup

**Spec:**
- Launch 5 goroutines — each should:
  - Sleep a random duration (0–100ms)
  - Print `"goroutine <id> done after <duration>"`
- First run WITHOUT WaitGroup: show that some goroutines don't finish before main exits (add a tiny sleep to show partial output)
- Then fix it WITH `sync.WaitGroup`
- After all goroutines finish, print `"all done — total goroutines still running: <n>"`

**Skill practiced:** Goroutine basics, WaitGroup, closure variable capture bug.

**Hint:** If you write `go func() { fmt.Println(i) }()` inside a for loop, all goroutines will print the SAME final value of `i`. Fix: pass `i` as a function argument.

---

## Assignment 2: Worker Pool

**Spec:**
- Create a worker pool that processes jobs concurrently:
  - `jobs` channel: sends integers 1–20 to workers
  - `results` channel: workers send `job * job` (squared)
  - Start exactly 3 workers
  - Each worker should print `"worker <id> processing job <n>"`
  - Collect all results and print them after all jobs are done
- Use `sync.WaitGroup` to know when all workers are done, then close `results`

**Skill practiced:** Worker pool pattern, channel-based job distribution, WaitGroup for worker lifecycle.

**Hint:**
```go
jobs := make(chan int, 20)
results := make(chan int, 20)

// start workers
for w := 1; w <= 3; w++ {
    wg.Add(1)
    go worker(w, jobs, results, &wg)
}

// send jobs
for j := 1; j <= 20; j++ {
    jobs <- j
}
close(jobs)

// wait and close results
go func() { wg.Wait(); close(results) }()

// collect results
for r := range results { ... }
```

---

## Assignment 3: First Result Wins

**Spec:**
- Write `firstResult(ctx context.Context, sources []func(context.Context) (string, error)) (string, error)`
- It launches all sources concurrently
- Returns the FIRST successful result (cancel the rest)
- If all sources fail, return the last error
- If the context is cancelled before any result, return context error
- Test with:
  - 3 "sources" that sleep 30ms, 50ms, 100ms and return different strings
  - Run with a 200ms timeout — the 30ms one should win
  - Run with a 20ms timeout — all should be cancelled

**Skill practiced:** Context cancellation, select, coordinating multiple goroutines.

**Hint:** Create a `context.WithCancel` derived from the input ctx. When you get the first result, call `cancel()`. Use a channel for results and a channel for errors.
