// This is just a simplified look into sync.Mutex internals.
package sync

import (
	"sync/atomic"
	"unsafe"
)

type Mutex struct {
	state int32 // 32 bit - bit 0 lock - bit 1 goroutine woken - bit 2 starvation - (3-31) waiting
	sema  uint32
}

func (m *Mutex) Lock() {
	// Fast path: grab unlocked mutex.
	if atomic.CompareAndSwapInt32(&m.state, 0, mutexLocked) {
		if race.Enabled {
			race.Acquire(unsafe.Pointer(m))
		}
		return
	}
	// Slow path (outlined so that the fast path can be inlined)
	m.lockSlow()
}
