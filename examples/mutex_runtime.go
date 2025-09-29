// This is just a simplified look into sync.Mutex internals.
// Real implementation is in Go runtime (runtime/sema.go).

package main

import "fmt"

type SimpleMutex struct {
	locked bool
}

func (m *SimpleMutex) Lock() {
	if m.locked {
		fmt.Println("waiting... (in reality goroutine would be parked)")
	}
	m.locked = true
}

func (m *SimpleMutex) Unlock() {
	m.locked = false
}

func main() {
	var m SimpleMutex
	m.Lock()
	fmt.Println("Locked once")
	m.Unlock()
	fmt.Println("Unlocked")
}
