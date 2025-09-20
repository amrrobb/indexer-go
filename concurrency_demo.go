package main

import (
	"fmt"
	"sync"
	"time"
)

// 🔄 CONCURRENCY DEMO: Go vs JavaScript Async Patterns

func main() {
	fmt.Println("🚀 Go Concurrency Demo")
	fmt.Println("======================")

	// Example 1: Sequential (like normal function calls)
	fmt.Println("\n1️⃣ Sequential Execution (like JavaScript without async):")
	start := time.Now()

	result1 := simulateAPICall("Block 1", 1*time.Second)
	result2 := simulateAPICall("Block 2", 1*time.Second)
	result3 := simulateAPICall("Block 3", 1*time.Second)

	fmt.Printf("Results: %s, %s, %s\n", result1, result2, result3)
	fmt.Printf("⏱️ Sequential took: %v\n", time.Since(start))

	// Example 2: Goroutines (like JavaScript async/await)
	fmt.Println("\n2️⃣ Concurrent with Goroutines (like JavaScript async):")
	start = time.Now()

	// Method A: Using channels (Go's preferred way)
	concurrentWithChannels()
	fmt.Printf("⏱️ Concurrent took: %v\n", time.Since(start))

	// Example 3: More advanced - fetching multiple blocks at once
	fmt.Println("\n3️⃣ Fetching Multiple Blocks Concurrently:")
	start = time.Now()
	fetchMultipleBlocks()
	fmt.Printf("⏱️ Multiple blocks took: %v\n", time.Since(start))
}

// Simulates an API call (like HTTP request to Ethereum)
func simulateAPICall(name string, duration time.Duration) string {
	fmt.Printf("  🔄 Starting %s...\n", name)
	time.Sleep(duration) // Simulates network delay
	fmt.Printf("  ✅ Completed %s\n", name)
	return fmt.Sprintf("Result_%s", name)
}

// Method A: Using channels (Go's async/await equivalent)
func concurrentWithChannels() {
	// Create channels to receive results
	ch1 := make(chan string)
	ch2 := make(chan string)
	ch3 := make(chan string)

	// Start goroutines (like calling async functions)
	go func() {
		result := simulateAPICall("Block 1", 1*time.Second)
		ch1 <- result // Send result to channel
	}()

	go func() {
		result := simulateAPICall("Block 2", 1*time.Second)
		ch2 <- result
	}()

	go func() {
		result := simulateAPICall("Block 3", 1*time.Second)
		ch3 <- result
	}()

	// Wait for all results (like awaiting promises)
	result1 := <-ch1 // Wait for result from channel 1
	result2 := <-ch2 // Wait for result from channel 2
	result3 := <-ch3 // Wait for result from channel 3

	fmt.Printf("Results: %s, %s, %s\n", result1, result2, result3)
}

// Method B: Using sync.WaitGroup (like Promise.all)
func fetchMultipleBlocks() {
	// WaitGroup waits for goroutines to complete
	var wg sync.WaitGroup

	// Slice to store results (need mutex for thread safety)
	var mu sync.Mutex
	results := make([]string, 0, 5)

	// Start 5 concurrent "block fetches"
	for i := 1; i <= 5; i++ {
		wg.Add(1) // Tell WaitGroup we're starting a goroutine

		go func(blockNum int) {
			defer wg.Done() // Tell WaitGroup this goroutine is done

			result := simulateAPICall(
				fmt.Sprintf("Block %d", blockNum),
				500*time.Millisecond,
			)

			// Thread-safe append to results
			mu.Lock()
			results = append(results, result)
			mu.Unlock()
		}(i) // Pass i as parameter to avoid closure issues
	}

	wg.Wait() // Wait for all goroutines to complete (like Promise.all)

	fmt.Printf("Got %d results: %v\n", len(results), results)
}

/*
🔍 KEY GO CONCEPTS DEMONSTRATED:

1. **Goroutines**: `go func()` - like calling an async function
2. **Channels**: `make(chan string)` - for goroutine communication
3. **Channel Operations**:
   - `ch <- value` (send to channel)
   - `value := <-ch` (receive from channel, blocks until available)
4. **sync.WaitGroup**: Like Promise.all() - wait for multiple operations
5. **sync.Mutex**: Thread-safe access to shared data
6. **Anonymous functions**: `go func() { ... }()` - immediate execution
7. **Closures**: Functions capturing variables from outer scope

🆚 COMPARISON WITH JAVASCRIPT:

JavaScript:                     Go:
-----------                     ---
async function getData() {      func getData() (string, error) {
  const result = await fetch()    result, err := http.Get()
  return result                   return result, err
}                               }

Promise.all([p1, p2, p3])      var wg sync.WaitGroup
                               // start goroutines
                               wg.Wait()

await promise                  result := <-channel

🎯 WHEN TO USE EACH PATTERN:

- **Channels**: When you need to pass data between goroutines
- **WaitGroup**: When you just need to wait for operations to complete
- **sync.Mutex**: When multiple goroutines access shared data

In Phase 3, we'll use these patterns to fetch multiple Ethereum blocks concurrently!
*/