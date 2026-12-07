package main

import (
	"fmt"
	"sync"
	"time"
	"errors"
)

var (
	ErrTimeout = errors.New("operation timed out")
)

func main() {
	buffchan := make(chan int, 5)
	
	var wg sync.WaitGroup
	
	for i := 0; i < 3; i++ {
		wg.Add(1)
		index := i
		go worker(buffchan, &wg, index)
	}
	
	for i := 0; i < 20; i++ {
		time.Sleep(5*time.Microsecond)
		buffchan <- i
	}
		
	close(buffchan)
	wg.Wait()
	
	resultCh := make(chan string, 1)
	
	result, err := withTimeout(resultCh, 100*time.Millisecond)
	
	time.Sleep(50*time.Millisecond)
	
	wg.Add(1)
	go func() {
		defer wg.Done()
		resultCh <- "Faizan"
	}()
	wg.Wait()
	
	if err != nil {
		if errors.Is(err, ErrTimeout) {
			fmt.Println("Timeout occurred")
		} else {
			fmt.Println("Error occurred:", err)
		}
	} else {
		fmt.Println("Result: ", result)
	}
	
	input1 := generate(1,2,3,4,5,6,7,8,9,10)
	filtered := filter(input1, func(num int) (bool) {
		return num%2 == 0
	})
	transformed := transform(filtered, func(num int) int {
		return num * num
	})
	
	array :=[]int{}
	for num := range transformed {
		array = append(array, num)
	}
	
	fmt.Println(array)
	
}

func worker(ch <-chan int, wg *sync.WaitGroup, index int) {
	defer wg.Done()
	count := 0
	for job := range ch {
		count++
		fmt.Printf("Worker[%d] Got Job[%d]\n", index, job)
	}
	
	fmt.Printf("Total Jobs Processed By Woker[%d]: %d\n", index, count)
}

func withTimeout(resultCh <-chan string, d time.Duration) (string, error) {
	select {
		case <-time.After(d): 
			return "", ErrTimeout
		case result := <-resultCh:
			return result, nil
	}
}

func generate(nums ...int) <- chan int {
	input := make(chan int, len(nums))
	for _, num := range nums {
		input <- num
	}
	close(input)
	return input
}

func filter(in <-chan int, predicate func(int) (bool)) <-chan int {
	out := make(chan int, len(in))
	
	for num := range in {
		if predicate(num) {
			out <- num
		}
	}
	close(out)
	return out
}

func transform(in <-chan int, fn func(int) int) <-chan int {
	out := make(chan int, len(in))
	
	for num := range in {
		out <- fn(num)
	}
	close(out)
	return out
}