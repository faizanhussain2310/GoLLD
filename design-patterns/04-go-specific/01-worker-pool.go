// =============================================================================
// GO-SPECIFIC PATTERN 1: WORKER POOL
// =============================================================================
//
// WHAT IT IS:
//   A fixed number of goroutines ("workers") process tasks from a shared queue
//   (channel). Controls concurrency — prevents spawning one goroutine per task
//   which can blow up memory and scheduler overhead at scale.
//
// CLASSIC EQUIVALENT:
//   Thread pool in Java (ExecutorService). Not in GoF — a concurrency pattern.
//
// WHY GO-SPECIFIC:
//   Goroutines + channels make this trivially expressible. In Java you need
//   ExecutorService, Callable, Future, ThreadPoolExecutor. In Go: 10 lines.
//
// =============================================================================

package gospecific

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

// ─────────────────────────────────────────────────────────────────────────────
// BASIC WORKER POOL
// ─────────────────────────────────────────────────────────────────────────────

type Job struct {
	ID      int
	Payload string
}

type Result struct {
	JobID  int
	Output string
	Err    error
}

// WorkerPool processes jobs with N workers. Caller submits jobs, reads results.
type WorkerPool struct {
	workers int
	jobs    chan Job
	results chan Result
	wg      sync.WaitGroup
}

func NewWorkerPool(workers, jobBufSize int) *WorkerPool {
	return &WorkerPool{
		workers: workers,
		jobs:    make(chan Job, jobBufSize),
		results: make(chan Result, jobBufSize),
	}
}

func (p *WorkerPool) Start() {
	for i := 0; i < p.workers; i++ {
		p.wg.Add(1)
		go p.worker(i)
	}
	// Close results when all workers done
	go func() {
		p.wg.Wait()
		close(p.results)
	}()
}

func (p *WorkerPool) worker(id int) {
	defer p.wg.Done()
	for job := range p.jobs { // exits when p.jobs is closed
		time.Sleep(10 * time.Millisecond) // simulate work
		p.results <- Result{
			JobID:  job.ID,
			Output: fmt.Sprintf("worker-%d processed: %s", id, job.Payload),
		}
	}
}

// Submit sends a job to the pool. Blocks if job channel is full.
func (p *WorkerPool) Submit(job Job) { p.jobs <- job }

// Close signals no more jobs and waits for workers to finish.
func (p *WorkerPool) Close() { close(p.jobs) }

// Results returns the results channel for the caller to range over.
func (p *WorkerPool) Results() <-chan Result { return p.results }

// ─────────────────────────────────────────────────────────────────────────────
// ADVANCED WORKER POOL with context cancellation + error handling
// ─────────────────────────────────────────────────────────────────────────────

type Task[T, R any] struct {
	Input T
	done  chan struct{}
	out   R
	err   error
}

// GenericPool processes tasks of type T → R with N workers.
// Uses generics for type safety.
type GenericPool[T, R any] struct {
	tasks     chan *Task[T, R]
	fn        func(ctx context.Context, input T) (R, error)
	wg        sync.WaitGroup
	cancel    context.CancelFunc
	ctx       context.Context
	errors    atomic.Uint64
	processed atomic.Uint64
}

func NewGenericPool[T, R any](ctx context.Context, workers int, fn func(context.Context, T) (R, error)) *GenericPool[T, R] {
	ctx, cancel := context.WithCancel(ctx)
	p := &GenericPool[T, R]{
		tasks:  make(chan *Task[T, R], workers*2),
		fn:     fn,
		cancel: cancel,
		ctx:    ctx,
	}
	for i := 0; i < workers; i++ {
		p.wg.Add(1)
		go p.run()
	}
	return p
}

func (p *GenericPool[T, R]) run() {
	defer p.wg.Done()
	for {
		select {
		case <-p.ctx.Done():
			return
		case task, ok := <-p.tasks:
			if !ok {
				return
			}
			task.out, task.err = p.fn(p.ctx, task.Input)
			if task.err != nil {
				p.errors.Add(1)
			}
			p.processed.Add(1)
			close(task.done)
		}
	}
}

// Submit enqueues a task and returns a future-like *Task.
// Caller blocks on task.done to get the result.
func (p *GenericPool[T, R]) Submit(input T) *Task[T, R] {
	task := &Task[T, R]{Input: input, done: make(chan struct{})}
	p.tasks <- task
	return task
}

// Wait blocks until the task is done. Returns result and error.
func (t *Task[T, R]) Wait() (R, error) {
	<-t.done
	return t.out, t.err
}

func (p *GenericPool[T, R]) Close() {
	close(p.tasks)
	p.wg.Wait()
}

func (p *GenericPool[T, R]) Stats() (processed, errors uint64) {
	return p.processed.Load(), p.errors.Load()
}

// =============================================================================
// DEMO
// =============================================================================

func WorkerPoolDemo() {
	fmt.Println("=== Basic Worker Pool ===")

	pool := NewWorkerPool(3, 10)
	pool.Start()

	// Submit 10 jobs
	go func() {
		for i := 1; i <= 10; i++ {
			pool.Submit(Job{ID: i, Payload: fmt.Sprintf("item-%d", i)})
		}
		pool.Close()
	}()

	// Collect results
	for result := range pool.Results() {
		fmt.Printf("Result[%d]: %s\n", result.JobID, result.Output)
	}

	fmt.Println("\n=== Generic Pool ===")

	ctx := context.Background()
	fn := func(ctx context.Context, input string) (string, error) {
		time.Sleep(5 * time.Millisecond)
		return "processed: " + input, nil
	}

	gpool := NewGenericPool(ctx, 4, fn)

	// Submit all tasks, collect futures
	var futures []*Task[string, string]
	for i := 0; i < 8; i++ {
		futures = append(futures, gpool.Submit(fmt.Sprintf("item-%d", i)))
	}
	gpool.Close()

	// Wait for each result
	for _, f := range futures {
		result, err := f.Wait()
		if err != nil {
			fmt.Println("error:", err)
		} else {
			fmt.Println(result)
		}
	}

	processed, errs := gpool.Stats()
	fmt.Printf("processed=%d errors=%d\n", processed, errs)
}

// =============================================================================
// TRADEOFFS
// =============================================================================
//
// WHEN TO USE:
//   - CPU-bound work: image resizing, encoding, crypto — bound workers to runtime.NumCPU().
//   - I/O-bound work: HTTP calls, DB queries — workers can be higher (50-500).
//   - Rate-limiting: don't want more than N concurrent outbound connections.
//   - Job queues: tasks arrive continuously, workers process at their own pace.
//
// WHEN NOT TO USE:
//   - ❌ If each task is independent and extremely fast — pool overhead isn't worth it.
//   - ❌ If tasks need to run on specific goroutines (rare in Go, relevant in some CGo scenarios).
//
// POOL SIZE RULES OF THUMB:
//   CPU-bound:  workers = runtime.NumCPU()
//   I/O-bound:  workers = N × runtime.NumCPU() (tune with profiling, typically 10-100x)
//   Rate limit: workers = max concurrent connections your dependency supports
//
// PITFALLS:
//   ❌ Not calling wg.Add BEFORE go — race between Add and Wait.
//   ❌ Closing the jobs channel from inside a worker — panics.
//      Only the producer closes the channel.
//   ❌ Forgetting to drain the results channel if the pool is abandoned early.
//   ❌ Workers panic and exit silently — use recover() inside the worker.
//   ❌ Pool with no timeout — a hanging worker blocks the pool forever.
//      Use context.WithTimeout passed to the work function.
//
// REAL-WORLD GO:
//   - net/http server: each request gets a goroutine, but the server limits
//     the total via MaxConnsPerHost and transport settings.
//   - database/sql: built-in connection pool (SetMaxOpenConns, SetMaxIdleConns).
//   - encoding/json: uses sync.Pool internally for buffer reuse.
//   - asynq, machinery, river: job queue libraries built on worker pool pattern.
// =============================================================================
