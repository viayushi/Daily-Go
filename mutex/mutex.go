package main

import (
	"fmt"
	"sync"
)

type post struct {
	views int
	mu    sync.Mutex
}

func (p *post) inc(wg *sync.WaitGroup) {
	defer wg.Done()
	p.mu.Lock()
	p.views += 1
	p.mu.Unlock()
}
func main() {
	var wg sync.WaitGroup
	myPost := post{views: 0}

	for i := 0; i < 100; i++ {
		wg.Add(1)
		go myPost.inc(&wg)
	}
	wg.Wait()
	fmt.Println(myPost.views)
}

/*
 * CONCURRENCY NOTE: MUTEX (Mutual Exclusion)
 * 1. PURPOSE: Prevents data races when multiple goroutines access
 * the same memory location simultaneously.
 * 2. THE PATTERN: Lock -> Modify -> Unlock (always via defer).
 * 3. DEADLOCKS: If you call 'Lock' twice on the same mutex
 * within the same goroutine, you will deadlock.
 * 4. PERFORMANCE: Excessive locking creates "contention." If you
 * have highly frequent writes, consider using 'sync.RWMutex'
 * (Read/Write Mutex) to allow multiple simultaneous readers.
 */
