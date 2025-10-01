package main

import (
	"fmt"
	"sync"
)

func withMutex() {
	var mu sync.Mutex
	var counter int

	var wg sync.WaitGroup
	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			mu.Lock()
			defer mu.Unlock()
			counter++
		}()
	}
	wg.Wait()
	fmt.Println("withMutex counter =", counter)
}

func withChannel() {
	ch := make(chan int)
	go func() {
		counter := 0
		for v := range ch {
			counter += v
			fmt.Println("withChannel counter =", counter)
		}
	}()
	ch <- 1
	ch <- 1
	ch <- 1
	close(ch)
}

func main() {
	withMutex()
	withChannel()
}
