package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	fmt.Println("🔒 Mutex Explanation")
	fmt.Println("====================")

	// Problem: What happens WITHOUT mutex?
	fmt.Println("\n❌ WITHOUT Mutex (Race Condition):")
	withoutMutex()

	// Solution: WITH mutex
	fmt.Println("\n✅ WITH Mutex (Thread Safe):")
	withMutex()
}

// Demonstrates the problem without mutex
func withoutMutex() {
	var wg sync.WaitGroup
	balance := 1000 // Shared variable - DANGER!

	// Start 3 goroutines that modify balance
	for i := 1; i <= 3; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()

			for j := 0; j < 100; j++ {
				// ⚠️ RACE CONDITION: Multiple goroutines modify balance
				// What happens:
				// 1. Goroutine A reads balance = 1000
				// 2. Goroutine B reads balance = 1000 (same value!)
				// 3. Goroutine A calculates 1000 + 10 = 1010
				// 4. Goroutine B calculates 1000 + 10 = 1010
				// 5. Both write 1010, but we expected 1020!

				oldBalance := balance
				time.Sleep(1 * time.Microsecond) // Simulate processing time
				balance = oldBalance + 10

				if j%50 == 0 {
					fmt.Printf("  Worker %d: balance = %d\n", workerID, balance)
				}
			}
		}(i)
	}

	wg.Wait()
	fmt.Printf("Final balance WITHOUT mutex: %d (should be %d)\n", balance, 1000+(3*100*10))
}

// Demonstrates the solution with mutex
func withMutex() {
	var wg sync.WaitGroup
	var mu sync.Mutex // Mutex = "Mutual Exclusion"
	balance := 1000   // Shared variable - now protected!

	// Start 3 goroutines that modify balance
	for i := 1; i <= 3; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()

			for j := 0; j < 100; j++ {
				// 🔒 MUTEX PROTECTION:
				mu.Lock()   // "Lock the resource, I'm using it"
				// Only ONE goroutine can be here at a time
				// Others wait at mu.Lock() until mu.Unlock() is called

				oldBalance := balance
				time.Sleep(1 * time.Microsecond) // Simulate processing time
				balance = oldBalance + 10

				mu.Unlock() // "Done using resource, others can use it"

				if j%50 == 0 {
					// This read is also protected
					mu.Lock()
					fmt.Printf("  Worker %d: balance = %d\n", workerID, balance)
					mu.Unlock()
				}
			}
		}(i)
	}

	wg.Wait()
	mu.Lock()
	fmt.Printf("Final balance WITH mutex: %d (should be %d)\n", balance, 1000+(3*100*10))
	mu.Unlock()
}

/*
🔍 KEY POINTS ABOUT MUTEX:

1. **What is Mutex?**
   - "Mutual Exclusion" - only one goroutine can access resource at a time
   - Like a bathroom door lock - only one person inside at a time

2. **When do you need Mutex?**
   - When multiple goroutines access the SAME variable/data
   - Reading is usually safe, but writing needs protection
   - In our original code: `results = append(results, result)`

3. **Lock/Unlock Pattern**:
   mu.Lock()      // "I'm using this resource"
   // critical section - only one goroutine here
   balance += 10
   mu.Unlock()    // "Done, others can use it now"

4. **Real World Example**:
   Think of a bank account:
   - Without mutex: Two withdrawals might read same balance, both succeed
   - With mutex: One withdrawal waits for the other to complete

5. **JavaScript Comparison**:
   JavaScript is single-threaded, so no need for mutex
   But Web Workers would need similar protection (Atomics, SharedArrayBuffer)

6. **Common Mistake**:
   mu.Lock()
   if someCondition {
       return // ❌ DEADLOCK! Never called mu.Unlock()
   }
   mu.Unlock()

   Better:
   mu.Lock()
   defer mu.Unlock() // ✅ Always unlocks, even if return early
*/