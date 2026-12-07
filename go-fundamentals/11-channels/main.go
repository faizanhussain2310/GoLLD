// Topic 11: Channels — communication between goroutines
//
// KEY CONCEPTS:
//   - Unbuffered channels: synchronous (rendezvous) — sender blocks until receiver ready
//   - Buffered channels: async up to capacity — sender blocks only when buffer full
//   - Directional types chan<- (send-only) and <-chan (receive-only)
//   - close(ch) signals no more values; range over channel reads until closed
//   - Sending to closed channel panics; receiving from closed returns zero value
//   - select: multiplex on multiple channel operations
//   - Pipeline pattern: stage1 | stage2 | stage3
//   - Fan-out and Fan-in patterns
//
// CHANNEL AXIOMS (memorize):
//   - Send on nil channel: blocks forever
//   - Receive from nil channel: blocks forever
//   - Send on closed channel: PANIC
//   - Receive from closed channel: returns (zero, false) immediately
//   - close(nil channel): PANIC
//
// HOW TO RUN:
//   cd go-fundamentals && go run ./11-channels/
package main

import (
	"fmt"
	"time"
)

func main() {
	// --- Section: Unbuffered Channel ---
	fmt.Println("=== Unbuffered Channel (synchronous) ===")

	ch := make(chan int) // unbuffered

	go func() {
		fmt.Println("sender: sending 42")
		ch <- 42 // BLOCKS until someone receives
		fmt.Println("sender: value was received")
	}()

	time.Sleep(50 * time.Millisecond) // let sender reach the send
	val := <-ch                       // receive — unblocks the sender
	fmt.Println("receiver: got", val)
	time.Sleep(10 * time.Millisecond)

	// --- Section: Buffered Channel ---
	fmt.Println("\n=== Buffered Channel (async up to capacity) ===")

	bch := make(chan int, 3) // buffered with capacity 3

	// Sender does not block until buffer is full
	bch <- 1
	bch <- 2
	bch <- 3
	fmt.Println("sent 3 values without blocking")
	// bch <- 4 // would block here — buffer is full

	fmt.Println("received:", <-bch) // 1
	fmt.Println("received:", <-bch) // 2
	fmt.Println("received:", <-bch) // 3

	// --- Section: Range over Channel ---
	fmt.Println("\n=== Range over Channel ===")

	numCh := make(chan int, 5)
	for i := 1; i <= 5; i++ {
		numCh <- i
	}
	close(numCh) // MUST close to signal end — otherwise range blocks forever

	for n := range numCh { // reads until channel is closed AND empty
		fmt.Printf("%d ", n)
	}
	fmt.Println()

	// --- Section: Directional Channels ---
	fmt.Println("\n=== Directional Channel Types ===")

	// Using directional types in function signatures enforces intent.
	// The function can only send — compiler prevents accidentally receiving.
	producer := func(out chan<- string) { // send-only
		out <- "hello"
		out <- "world"
		close(out)
	}

	consumer := func(in <-chan string) { // receive-only
		for msg := range in {
			fmt.Println("got:", msg)
		}
	}

	pipe := make(chan string, 2)
	producer(pipe)
	consumer(pipe)

	// --- Section: Select ---
	fmt.Println("\n=== Select Statement ===")

	ch1 := make(chan string, 1)
	ch2 := make(chan string, 1)

	go func() {
		time.Sleep(30 * time.Millisecond)
		ch1 <- "from ch1"
	}()
	go func() {
		time.Sleep(10 * time.Millisecond)
		ch2 <- "from ch2"
	}()

	// select picks whichever channel is ready first
	for i := 0; i < 2; i++ {
		select {
		case msg := <-ch1:
			fmt.Println("select received:", msg)
		case msg := <-ch2:
			fmt.Println("select received:", msg)
		}
	}

	// --- Section: Non-blocking select with default ---
	fmt.Println("\n=== Non-blocking select (default) ===")

	nch := make(chan int)
	select {
	case v := <-nch:
		fmt.Println("received:", v)
	default:
		fmt.Println("no value ready — default executed (non-blocking)")
	}

	// --- Section: Timeout with time.After ---
	fmt.Println("\n=== Timeout with time.After ===")

	slowCh := make(chan string)
	go func() {
		time.Sleep(200 * time.Millisecond)
		slowCh <- "slow result"
	}()

	select {
	case result := <-slowCh:
		fmt.Println("got:", result)
	case <-time.After(50 * time.Millisecond):
		fmt.Println("timed out waiting for slow result")
	}

	// --- Section: Pipeline Pattern ---
	fmt.Println("\n=== Pipeline Pattern ===")

	// Stage 1: generate numbers
	// Stage 2: square them
	// Stage 3: print them
	// Each stage is a goroutine, connected by channels.
	naturals := generate(1, 2, 3, 4, 5)
	squares := squareStage(naturals)

	fmt.Print("pipeline output: ")
	for sq := range squares {
		fmt.Printf("%d ", sq)
	}
	fmt.Println()

	// --- Section: Fan-out / Fan-in ---
	fmt.Println("\n=== Fan-out and Fan-in ===")

	// Fan-out: distribute work to multiple goroutines
	// Fan-in: merge results from multiple goroutines into one channel
	jobs := generate(1, 2, 3, 4, 5, 6)

	// Fan-out: 3 workers
	w1 := squareStage(jobs) // Note: sharing a channel among workers is fan-out
	// For true fan-out, we'd split the jobs channel — simplified here

	fmt.Print("fan-out result: ")
	for r := range w1 {
		fmt.Printf("%d ", r)
	}
	fmt.Println()

	// --- Section: Done channel pattern ---
	fmt.Println("\n=== Done Channel Pattern ===")

	done := make(chan struct{}) // struct{} uses 0 bytes — idiomatic signal channel
	counter := make(chan int, 10)

	go func() {
		for i := 0; ; i++ {
			select {
			case <-done:
				fmt.Println("counter goroutine exiting")
				return
			case counter <- i:
			}
		}
	}()

	// Read a few values then signal done
	for i := 0; i < 5; i++ {
		fmt.Print(<-counter, " ")
	}
	fmt.Println()
	close(done) // signal the goroutine to stop
	time.Sleep(10 * time.Millisecond)
}

// --- Section: Pipeline Functions ---

// generate creates a channel and sends values to it.
// Returns a receive-only channel — callers can only receive.
func generate(nums ...int) <-chan int {
	out := make(chan int)
	go func() {
		for _, n := range nums {
			out <- n
		}
		close(out)
	}()
	return out
}

// squareStage reads from in, squares each value, sends to output channel.
// Both channels are directional — clearly communicates data flow direction.
func squareStage(in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		for n := range in {
			out <- n * n
		}
		close(out) // close output when input is exhausted
	}()
	return out
}
