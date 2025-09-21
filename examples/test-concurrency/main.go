// Package main demonstrates Go concurrency concepts with goroutines and channels
// This shows the fundamentals we learned in Phase 3
package main

import (
	"context"
	"fmt"
	"math/rand"
	"strings"
	"sync"
	"time"
)

func main() {
	fmt.Println("🚀 Phase 3: Goroutines & Concurrency Demo")
	fmt.Println("==========================================")

	// STEP 1: Basic Goroutines
	fmt.Println("\n📋 STEP 1: Basic Goroutines")
	demoBasicGoroutines()

	// STEP 2: Goroutines with WaitGroups
	fmt.Println("\n📋 STEP 2: Goroutines with WaitGroups")
	demoWaitGroups()

	// STEP 3: Basic Channels
	fmt.Println("\n📋 STEP 3: Basic Channels")
	demoBasicChannels()

	// STEP 4: Buffered Channels
	fmt.Println("\n📋 STEP 4: Buffered Channels")
	demoBufferedChannels()

	// STEP 5: Worker Pool Pattern
	fmt.Println("\n📋 STEP 5: Worker Pool Pattern")
	demoWorkerPool()

	// STEP 6: Context Cancellation
	fmt.Println("\n📋 STEP 6: Context Cancellation")
	demoContextCancellation()

	// STEP 7: Real-world Example: Concurrent Block Processing
	fmt.Println("\n📋 STEP 7: Real-world Example - Concurrent Block Processing")
	demoBlockProcessing()

	fmt.Println("\n" + strings.Repeat("=", 60))
	fmt.Println("🎯 PHASE 3 COMPLETE - CONCURRENCY MASTERED!")
	fmt.Println(strings.Repeat("=", 60))
	fmt.Println("\n🏆 What you've learned:")
	fmt.Println("  ✅ Goroutines - lightweight concurrency primitives")
	fmt.Println("  ✅ Channels - safe communication between goroutines")
	fmt.Println("  ✅ Worker Pools - scalable concurrent processing")
	fmt.Println("  ✅ WaitGroups - coordinating multiple goroutines")
	fmt.Println("  ✅ Context Cancellation - graceful shutdown")
	fmt.Println("  ✅ Buffered Channels - performance optimization")
	fmt.Println("  ✅ Production Patterns - real-world applications")

	fmt.Println("\n🚀 Ready for Phase 4: Database Integration & Payment Detection!")
}

// STEP 1: Basic goroutines demonstration
func demoBasicGoroutines() {
	fmt.Println("   Starting 3 goroutines...")

	// Start 3 goroutines that run concurrently
	go printNumbers("Goroutine-1", 3)
	go printNumbers("Goroutine-2", 3)
	go printNumbers("Goroutine-3", 3)

	// Give goroutines time to complete
	time.Sleep(2 * time.Second)
	fmt.Println("   ✅ All goroutines completed")
}

func printNumbers(name string, count int) {
	for i := 1; i <= count; i++ {
		fmt.Printf("   %s: %d\n", name, i)
		time.Sleep(300 * time.Millisecond) // Simulate work
	}
}

// STEP 2: Using WaitGroups to coordinate goroutines
func demoWaitGroups() {
	var wg sync.WaitGroup

	tasks := []string{"Task-A", "Task-B", "Task-C", "Task-D"}

	fmt.Printf("   Starting %d tasks with WaitGroup...\n", len(tasks))

	for _, task := range tasks {
		wg.Add(1) // Increment counter
		go func(taskName string) {
			defer wg.Done() // Decrement counter when done
			doWork(taskName, rand.Intn(500)+200) // Random work duration
		}(task)
	}

	wg.Wait() // Wait for all goroutines to finish
	fmt.Println("   ✅ All tasks completed with WaitGroup")
}

func doWork(taskName string, durationMs int) {
	fmt.Printf("   🔄 %s started (will take %dms)\n", taskName, durationMs)
	time.Sleep(time.Duration(durationMs) * time.Millisecond)
	fmt.Printf("   ✅ %s completed\n", taskName)
}

// STEP 3: Basic channel communication
func demoBasicChannels() {
	// Create a channel for string messages
	messages := make(chan string)

	// Start a goroutine that sends messages
	go func() {
		messages <- "Hello"
		messages <- "World"
		messages <- "from"
		messages <- "Channel"
		close(messages) // Close the channel when done
	}()

	// Receive messages from the channel
	fmt.Println("   Receiving messages from channel:")
	for msg := range messages {
		fmt.Printf("   📨 Received: %s\n", msg)
		time.Sleep(200 * time.Millisecond)
	}
	fmt.Println("   ✅ Channel closed, all messages received")
}

// STEP 4: Buffered channels for performance
func demoBufferedChannels() {
	// Buffered channel can hold 3 values without blocking
	bufferedCh := make(chan int, 3)

	fmt.Println("   Demonstrating buffered channel (capacity: 3)")

	// Send 3 values (won't block)
	bufferedCh <- 1
	bufferedCh <- 2
	bufferedCh <- 3
	fmt.Println("   📤 Sent 3 values to buffered channel (no blocking)")

	// Receive the values
	for i := 0; i < 3; i++ {
		val := <-bufferedCh
		fmt.Printf("   📥 Received: %d\n", val)
	}
	fmt.Println("   ✅ Buffered channel demo completed")
}

// STEP 5: Worker Pool Pattern (production-ready pattern)
func demoWorkerPool() {
	const numWorkers = 3
	const numJobs = 10

	// Create channels for jobs and results
	jobs := make(chan int, numJobs)
	results := make(chan int, numJobs)

	// Start workers
	fmt.Printf("   Starting %d workers...\n", numWorkers)
	for w := 1; w <= numWorkers; w++ {
		go worker(w, jobs, results)
	}

	// Send jobs
	fmt.Printf("   Sending %d jobs...\n", numJobs)
	for j := 1; j <= numJobs; j++ {
		jobs <- j
	}
	close(jobs)

	// Collect results
	fmt.Println("   Collecting results:")
	for r := 1; r <= numJobs; r++ {
		result := <-results
		fmt.Printf("   📊 Job result: %d\n", result)
	}
	fmt.Println("   ✅ Worker pool completed all jobs")
}

func worker(id int, jobs <-chan int, results chan<- int) {
	for job := range jobs {
		fmt.Printf("   👷 Worker %d processing job %d\n", id, job)
		time.Sleep(time.Duration(rand.Intn(200)+100) * time.Millisecond) // Simulate work
		results <- job * 2 // Send result
	}
}

// STEP 6: Context cancellation for graceful shutdown
func demoContextCancellation() {
	// Create context with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()

	fmt.Println("   Starting long-running task with 1-second timeout...")

	// Channel to receive completion signal
	done := make(chan bool)

	// Start long-running task
	go func() {
		select {
		case <-time.After(2 * time.Second): // Task would take 2 seconds
			fmt.Println("   ✅ Task completed normally")
			done <- true
		case <-ctx.Done():
			fmt.Println("   ⏹️  Task cancelled due to timeout")
			done <- false
		}
	}()

	// Wait for completion or cancellation
	completed := <-done
	if completed {
		fmt.Println("   Result: Task finished normally")
	} else {
		fmt.Println("   Result: Task was cancelled (context timeout)")
	}
	fmt.Println("   ✅ Context cancellation demo completed")
}

// STEP 7: Real-world example - concurrent block processing simulation
func demoBlockProcessing() {
	const numBlocks = 8
	const numWorkers = 3

	fmt.Printf("   Processing %d blocks with %d workers...\n", numBlocks, numWorkers)

	// Create channels
	blockJobs := make(chan BlockJob, numBlocks)
	results := make(chan BlockResult, numBlocks)

	// Start workers
	for i := 1; i <= numWorkers; i++ {
		go blockProcessor(i, blockJobs, results)
	}

	// Send block processing jobs
	startTime := time.Now()
	for blockNum := 1; blockNum <= numBlocks; blockNum++ {
		blockJobs <- BlockJob{
			BlockNumber: uint64(18500000 + blockNum),
			TxCount:     rand.Intn(200) + 50, // Random transaction count
		}
	}
	close(blockJobs)

	// Collect results
	totalTxs := 0
	for i := 0; i < numBlocks; i++ {
		result := <-results
		totalTxs += result.TransactionsProcessed
		fmt.Printf("   📦 Block %d: %d transactions, %d payments found\n",
			result.BlockNumber, result.TransactionsProcessed, result.PaymentsFound)
	}

	duration := time.Since(startTime)
	fmt.Printf("   ✅ Processed %d blocks with %d total transactions in %v\n",
		numBlocks, totalTxs, duration)
	fmt.Printf("   ⚡ Average: %.2f blocks/second\n", float64(numBlocks)/duration.Seconds())
}

// Block processing types for demonstration
type BlockJob struct {
	BlockNumber uint64
	TxCount     int
}

type BlockResult struct {
	BlockNumber            uint64
	TransactionsProcessed  int
	PaymentsFound         int
	ProcessingTime        time.Duration
}

func blockProcessor(workerID int, jobs <-chan BlockJob, results chan<- BlockResult) {
	for job := range jobs {
		startTime := time.Now()

		// Simulate block processing
		processingTime := time.Duration(rand.Intn(300)+100) * time.Millisecond
		time.Sleep(processingTime)

		// Simulate finding payments (random)
		paymentsFound := rand.Intn(job.TxCount/10 + 1)

		results <- BlockResult{
			BlockNumber:           job.BlockNumber,
			TransactionsProcessed: job.TxCount,
			PaymentsFound:         paymentsFound,
			ProcessingTime:        time.Since(startTime),
		}
	}
}

/*
🎯 KEY CONCEPTS DEMONSTRATED:

1. **Goroutines**: Lightweight threads that run concurrently
   - Use `go` keyword to start a goroutine
   - Much cheaper than OS threads (thousands can run simultaneously)

2. **Channels**: Safe communication between goroutines
   - `make(chan Type)` creates a channel
   - `<-ch` receives from channel, `ch <-` sends to channel
   - `close(ch)` closes a channel

3. **WaitGroups**: Coordinate multiple goroutines
   - `wg.Add(1)` before starting goroutine
   - `wg.Done()` when goroutine finishes
   - `wg.Wait()` waits for all to complete

4. **Worker Pools**: Production pattern for concurrent processing
   - Fixed number of workers process jobs from a queue
   - Scales well and prevents resource exhaustion

5. **Context**: Cancellation and timeouts
   - `context.WithTimeout()` for automatic cancellation
   - `ctx.Done()` channel signals cancellation
   - Essential for graceful shutdown

6. **Buffered Channels**: Performance optimization
   - Can hold values without blocking sender
   - Useful for producer/consumer patterns

NEXT: Phase 4 will use these patterns for concurrent payment processing!
*/