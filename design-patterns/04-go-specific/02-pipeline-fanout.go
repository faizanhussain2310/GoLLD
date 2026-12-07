// =============================================================================
// GO-SPECIFIC PATTERN 2: PIPELINE
// GO-SPECIFIC PATTERN 3: FAN-OUT / FAN-IN
// =============================================================================
//
// PIPELINE:
//   Data flows through a series of stages, each represented by a goroutine.
//   Each stage receives from the previous stage's channel and sends to the next.
//   Stages run concurrently — while stage 2 processes item N, stage 1 produces N+1.
//
// FAN-OUT:
//   One channel is distributed across multiple goroutines (workers). Each item
//   from the input is processed by exactly one worker.
//
// FAN-IN (MERGE):
//   Multiple channels are merged into a single output channel. Used after
//   fan-out to collect results, or to multiplex concurrent data sources.
//
// CLASSIC EQUIVALENT:
//   Unix pipes. Not in GoF — these are Go's answer to concurrent data processing.
//
// =============================================================================

package gospecific

import (
	"context"
	"fmt"
	"math"
	"sync"
)

// =============================================================================
// PIPELINE
// =============================================================================
//
// Rule: every stage takes a <-chan T and returns a <-chan U.
// Rule: every stage starts goroutines that read from in and write to out.
// Rule: stages close their output channel when done (signals downstream).
// Rule: stages respect ctx.Done() for cancellation.

// Stage 1: Generator — produces integers into a channel
func Generate(ctx context.Context, nums ...int) <-chan int {
	out := make(chan int, len(nums))
	go func() {
		defer close(out)
		for _, n := range nums {
			select {
			case <-ctx.Done():
				return
			case out <- n:
			}
		}
	}()
	return out
}

// Stage 2: Square — squares each integer
func Square(ctx context.Context, in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for n := range in {
			select {
			case <-ctx.Done():
				return
			case out <- n * n:
			}
		}
	}()
	return out
}

// Stage 3: Filter — only lets through values > threshold
func Filter(ctx context.Context, in <-chan int, threshold int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for n := range in {
			if n > threshold {
				select {
				case <-ctx.Done():
					return
				case out <- n:
				}
			}
		}
	}()
	return out
}

// Stage 4: Print — terminal stage, consumes the channel
func Collect(in <-chan int) []int {
	var results []int
	for n := range in {
		results = append(results, n)
	}
	return results
}

// ─────────────────────────────────────────────────────────────────────────────
// Typed pipeline using generics (Go 1.18+)
// ─────────────────────────────────────────────────────────────────────────────

// Stage is a function that transforms <-chan T to <-chan U.
// For same type T, use Stage[T, T].
type StageFn[T, U any] func(ctx context.Context, in <-chan T) <-chan U

// Map applies fn to each item — generic pipeline stage.
func Map[T, U any](ctx context.Context, in <-chan T, fn func(T) U) <-chan U {
	out := make(chan U)
	go func() {
		defer close(out)
		for item := range in {
			select {
			case <-ctx.Done():
				return
			case out <- fn(item):
			}
		}
	}()
	return out
}

// FilterCh filters items by predicate — generic pipeline stage.
func FilterCh[T any](ctx context.Context, in <-chan T, pred func(T) bool) <-chan T {
	out := make(chan T)
	go func() {
		defer close(out)
		for item := range in {
			if pred(item) {
				select {
				case <-ctx.Done():
					return
				case out <- item:
				}
			}
		}
	}()
	return out
}

// =============================================================================
// FAN-OUT / FAN-IN
// =============================================================================

// FanOut distributes items from one channel across N workers.
// Returns N channels — each worker writes to its own output channel.
func FanOut(ctx context.Context, in <-chan int, workers int) []<-chan int {
	outs := make([]<-chan int, workers)
	for i := 0; i < workers; i++ {
		out := make(chan int)
		outs[i] = out
		go func(ch chan int) {
			defer close(ch)
			for n := range in {
				// Expensive computation — each worker does it independently.
				// In a real fan-out, you'd pick ONE worker per item via the jobs channel.
				result := int(math.Sqrt(float64(n))) // simulate CPU work
				select {
				case <-ctx.Done():
					return
				case ch <- result:
				}
			}
		}(out)
	}
	return outs
}

// FanIn merges multiple channels into a single output channel.
// Closes output when ALL inputs are exhausted.
func FanIn[T any](ctx context.Context, inputs ...<-chan T) <-chan T {
	var wg sync.WaitGroup
	merged := make(chan T, len(inputs))

	output := func(c <-chan T) {
		defer wg.Done()
		for n := range c {
			select {
			case <-ctx.Done():
				return
			case merged <- n:
			}
		}
	}

	wg.Add(len(inputs))
	for _, c := range inputs {
		go output(c)
	}

	// Close merged when all inputs are done
	go func() {
		wg.Wait()
		close(merged)
	}()

	return merged
}

// ─────────────────────────────────────────────────────────────────────────────
// Fan-out via shared jobs channel (more common, simpler, avoids duplicate work)
// ─────────────────────────────────────────────────────────────────────────────
// Instead of distributing the INPUT channel across workers, you share a JOBS
// channel. Multiple workers read from the same channel. Each item goes to exactly
// one worker — Go's channel receive is already a mutex-free atomic pop.

func FanOutShared(ctx context.Context, in <-chan int, workers int) <-chan int {
	out := make(chan int, workers)
	var wg sync.WaitGroup

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for n := range in { // safe: only one goroutine receives each item
				result := n * n
				select {
				case <-ctx.Done():
					return
				case out <- result:
				}
			}
		}()
	}

	go func() {
		wg.Wait()
		close(out)
	}()

	return out
}

// =============================================================================
// DEMO
// =============================================================================

func PipelineDemo() {
	ctx := context.Background()

	fmt.Println("=== Basic Pipeline ===")
	// Pipeline: generate → square → filter → collect
	nums := Generate(ctx, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10)
	squared := Square(ctx, nums)
	filtered := Filter(ctx, squared, 25) // only squares > 25
	results := Collect(filtered)
	fmt.Println("squares > 25:", results) // [36, 49, 64, 81, 100]

	fmt.Println("\n=== Generic Pipeline ===")
	// Generic pipeline: generate strings, compute lengths, filter long ones
	words := make(chan string, 5)
	go func() {
		defer close(words)
		for _, w := range []string{"go", "gopher", "concurrency", "channel", "ok"} {
			words <- w
		}
	}()

	lengths := Map(ctx, words, func(w string) int { return len(w) })
	long := FilterCh(ctx, lengths, func(n int) bool { return n > 5 })
	var longWords []int
	for n := range long {
		longWords = append(longWords, n)
	}
	fmt.Println("word lengths > 5:", longWords) // [6, 11, 7]

	fmt.Println("\n=== Fan-out / Fan-in ===")
	// Create input
	inputs := make(chan int, 10)
	go func() {
		defer close(inputs)
		for i := 1; i <= 16; i++ {
			inputs <- i
		}
	}()

	// Fan-out to 4 workers (shared channel — each item goes to exactly one worker)
	merged := FanOutShared(ctx, inputs, 4)

	// Collect all results
	var fanResults []int
	for r := range merged {
		fanResults = append(fanResults, r)
	}
	// Note: order is non-deterministic (concurrent workers)
	fmt.Printf("fan-out results count: %d (squares of 1-16, unordered)\n", len(fanResults))

	fmt.Println("\n=== Context Cancellation in Pipeline ===")
	ctx2, cancel := context.WithCancel(context.Background())
	inf := make(chan int)
	go func() {
		defer close(inf)
		for i := 0; ; i++ {
			select {
			case <-ctx2.Done():
				return
			case inf <- i:
			}
		}
	}()
	sq := Square(ctx2, inf)

	// Read 5 then cancel
	for i := 0; i < 5; i++ {
		fmt.Println("pipeline value:", <-sq)
	}
	cancel() // cancels ctx2 → all stages exit via ctx.Done()
	fmt.Println("cancelled")
}

// =============================================================================
// TRADEOFFS
// =============================================================================
//
// PIPELINE:
//   ✅ Natural concurrency — stages overlap: stage N+1 starts before stage N finishes.
//   ✅ Memory efficient — data flows through one item at a time (no buffering entire dataset).
//   ✅ Composable — swap, add, remove stages without rewriting others.
//   ✅ Cancellable via context — all stages exit cleanly.
//   ❌ Debugging is harder — data in flight across goroutines, no single call stack.
//   ❌ Backpressure: a slow downstream stage stalls the upstream. Use buffered channels.
//   ❌ Error propagation: a stage that errors must signal downstream to stop.
//      Pattern: return (chan T, chan error) from each stage.
//
//   USE WHEN:
//   - Processing streams of data (log processing, ETL, image/video pipelines).
//   - Stages have different CPU/IO profiles — overlap them for throughput.
//   - Unix-style: generate | filter | transform | sink.
//
// FAN-OUT:
//   ✅ Parallelism — N items processed concurrently.
//   ✅ Shared jobs channel → no duplicate work, natural load balancing.
//   ❌ Output order is non-deterministic.
//   ❌ Workers must be stateless (or have their own state).
//
// FAN-IN:
//   ✅ Collect results from parallel workers into a single stream.
//   ❌ Merging order is non-deterministic.
//   ❌ If one input goroutine panics, others continue — result is incomplete.
//
// FAN-OUT + FAN-IN TOGETHER:
//   The canonical Go parallel processing pattern:
//     input → fan-out → [worker1, worker2, ... workerN] → fan-in → output
//
// REAL-WORLD GO:
//   - go/build package: compilation pipeline (parse → typecheck → codegen)
//   - image processing: decode → resize → encode
//   - log aggregation: read → parse → filter → ship
//   - Kafka consumer groups: fan-out across partition consumers
//   - golang.org/x/sync/errgroup — fan-out with first-error propagation
// =============================================================================
