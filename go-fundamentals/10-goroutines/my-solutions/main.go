package main

import (
	"context"
	"fmt"
	"math/rand"
	"runtime"
	"sync"
	"time"
)

func main() {
	for i := 0; i<5; i++ {
		go func(i int) {
			duration := time.Duration(rand.Intn(50))*time.Millisecond
			time.Sleep(duration)
			fmt.Printf("Goroutine %d Done After %t Duration\n", i, duration)
		}(i)
	}
	
	//wait for all goroutine to pass
	time.Sleep(100*time.Millisecond)
	
	var wg sync.WaitGroup
	for i := 0; i<5; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			
			duration := time.Duration(rand.Intn(50))*time.Millisecond
			time.Sleep(duration)
			fmt.Printf("Goroutine %d Done After %t Duration\n", i, duration)
		}(i)
	}
	wg.Wait()
	
	fmt.Println("Total Number Of Active Go-Routine: ", runtime.NumGoroutine())
	
	jobs := make(chan int, 20)
	result := make(chan int, 20)
	
	for i := 0; i<20; i++ {
		jobs <- i
	}
	close(jobs)
	
	for i := 0; i<3; i++ {
		go worker(jobs, result, &wg)
	}
	
	wg.Wait()
	close(result)
	
	for res := range result {
		fmt.Println(res)
	}
	
	parentContext, cancel := context.WithCancel(context.Background())
	
	for i := 0; i<3; i++ {
		go workerWithContext(parentContext, time.Duration((i+1) * 50) * time.Millisecond, 100*time.Millisecond)
	}
	
	for i := 0; i<3; i++ {
		go workerWithContext(parentContext, time.Duration((i+1) * 200) * time.Millisecond, 100*time.Millisecond)
	}

	
	time.Sleep(100*time.Millisecond)
	cancel()
}

func worker(jobs <-chan int, result chan<- int, wg *sync.WaitGroup) {
	defer wg.Done()
	
	for job := range jobs {
		result <- job * job
	}
}

func workerWithContext(ctx context.Context, sleepDuration time.Duration, timeout time.Duration) {
	time.Sleep(sleepDuration)
	select {
	case <-time.After(timeout):
		fmt.Println("Worker timed out")
	case <-ctx.Done():
		fmt.Println("Worker cancelled")
	default: 
		fmt.Println("Worker completed successfully")
	}
}
