package main

import (
	"fmt"
	"sync"
)

var mu1, mu2 sync.Mutex

func main() {
	var wg sync.WaitGroup
	wg.Add(2)

	// Goroutine 1
	go func() {
		defer wg.Done()
		mu1.Lock()
		defer mu1.Unlock()
		mu2.Lock()
		defer mu2.Unlock()
		fmt.Println("Goroutine 1 in critical section")
	}()

	// Goroutine 2
	go func() {
		defer wg.Done()
		mu1.Lock()
		defer mu1.Unlock()
		mu2.Lock()
		defer mu2.Unlock()
		fmt.Println("Goroutine 2 in critical section")
	}()

	wg.Wait()
}
