// package main

// import (
// 	"fmt"
// 	"sync"
// )

// func task(id int, w *sync.WaitGroup) {
// 	fmt.Println("doing task", id)
// 	defer w.Done()
// }

// func main() {
// 	var wg sync.WaitGroup
// 	for i := 0; i <= 10; i++ {
// 		wg.Add(1)
// 		go task(i, &wg)

// 		// go func(i int) {
// 		// 	fmt.Println(i)
// 		// }(i) // also written like this
// 	}
// 	wg.Wait()
// 	// time.Sleep(time.Second * 6)
// }

// inline/ anonymous function
// wait groups

package main

import (
	"fmt"
	"sync"
)

// We pass *sync.WaitGroup by pointer to ensure we modify the SAME counter.
func worker(id int, wg *sync.WaitGroup) {
	// Schedule the Done call to run when the function exits
	defer wg.Done()

	fmt.Printf("Worker %d starting...\n", id)
	// Simulate work
	fmt.Printf("Worker %d done.\n", id)
}

func main() {
	var wg sync.WaitGroup

	for i := 1; i <= 3; i++ {
		wg.Add(1)         // Increment counter before launching
		go worker(i, &wg) // Pass the pointer to the SAME WaitGroup
	}

	wg.Wait() // Block until counter is zero
	fmt.Println("All workers finished.")
}

/*
 * CONCURRENCY NOTE: GOROUTINES & WAITGROUPS
 * 1. THE POINTER RULE: Never pass 'sync.WaitGroup' by value!
 * - By Value = Copy (The main thread waits for a copy that never updates).
 * - By Pointer = Reference (All routines update the same memory).
 * 2. THE FLOW:
 * - wg.Add(n): Must happen BEFORE the 'go' keyword.
 * - wg.Done(): Should be called via 'defer' inside the routine.
 * - wg.Wait(): Blocks the main routine until counter == 0.
 * 3. DEADLOCK AVOIDANCE: If you 'Add' but forget to 'Done', your
 * program will freeze (Deadlock).
 */
// lightwait concurrent
// not operated by os managed by go runtime
// includes a scheluler
// m:n scheduling
// solutions .sleep, scan line, waitgroup used to cordinate multiple goroutines something like counter
// Sync.WaitGroup
