package main

import (
	"errors"
	"fmt"
)

func main() {
	printDivideResult(10, 2)
	printDivideResult(7, 0)
	printDivideResult(0, 5)
	
	value := func (n int) (int) {
		fmt.Println("computing for", n)
		return n * n
	}
	
	result := memoise(value)
	fmt.Println(result(5))
	fmt.Println(result(5))
	fmt.Println(result(6))
	
	fmt.Println("safeRun With Panic ", safeRun(func () {
		panic("panic in safeRun")
	}))
	
	fmt.Println("safeRun Without Panic ", safeRun(func () {
		fmt.Println("Everything Is Safe ")
	}))
}

func divide(a, b float64) (float64, error) {
	if  b == 0 {
		return 0, errors.New("Divide By 0")
	} 
	
	return a/b, nil
}

func printDivideResult(a, b float64) {
	result, err := divide(a, b)
	if err != nil {
		fmt.Println(err)
		// fmt.Errorf only CREATES an error value — it doesn't print anything.
		// The result was being silently discarded. Removed the dead call.
	} else {
		fmt.Println(result)
	}
}

func memoise(fn func(int) int) func(int) int {
	cache := make(map[int]int) // cache lives in the closure — shared across all calls
	return func(n int) int {
		if cached, ok := cache[n]; ok {
			return cached // cache hit — fn is NOT called again
		}
		result := fn(n)
		cache[n] = result // store result for next time same n is requested
		return result
	}
}

func safeRun(fn func()) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("recovered from panic: %v", r)
		}
	}()
	
	fn()
	return nil
}