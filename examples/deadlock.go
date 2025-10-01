package main

import (
	"fmt"
	"sync"
)

func main() {
	var mu sync.Mutex
	mu.Lock()

	go func() {
		fmt.Println("Goroutine trying to lock...")
		mu.Lock() // waits forever → deadlock
		defer mu.Unlock()
	}()

	// Main goroutine also waits forever
	mu.Lock()
}
