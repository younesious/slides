package main

import (
	"fmt"
	"sync"
)

var counter int
var mu sync.Mutex

func main() {
	var wg sync.WaitGroup

	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			mu.Lock()
			counter++
			fmt.Println("Goroutine", id, "incremented counter to", counter)
			mu.Unlock()
		}(i)
	}

	wg.Wait()
	fmt.Println("Final counter:", counter)
}
