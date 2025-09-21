// Package client - concurrent operations for blockchain clients
// This demonstrates Go's concurrency patterns with goroutines and channels
package client

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

// BlockData represents a fetched block with its metadata
// This struct will be passed through channels between goroutines
type BlockData struct {
	BlockNumber string      `json:"block_number"`
	ChainName   string      `json:"chain_name"`
	Data        interface{} `json:"data"`
	FetchTime   time.Time   `json:"fetch_time"`
	Error       error       `json:"error,omitempty"`
}

// WorkerStats tracks worker performance metrics
type WorkerStats struct {
	TotalJobs     int64
	SuccessfulJobs int64
	FailedJobs    int64
	StartTime     time.Time
}

// CircuitBreakerState represents circuit breaker status
type CircuitBreakerState int

const (
	CircuitClosed CircuitBreakerState = iota
	CircuitOpen
	CircuitHalfOpen
)

// ConcurrentBlockFetcher handles concurrent block fetching operations
// This demonstrates advanced worker pool patterns for production use
type ConcurrentBlockFetcher struct {
	client      BlockchainClient // Interface - works with any blockchain client
	chainName   string
	workerCount int              // Number of concurrent workers
	rateLimiter <-chan time.Time // Rate limiting channel

	// Production features
	stats         WorkerStats
	circuitBreaker struct {
		state       CircuitBreakerState
		failureCount int64
		lastFailure  time.Time
		mutex       sync.RWMutex
	}
	shutdownChan chan struct{}
	gracefulShutdown bool
}

// NewConcurrentBlockFetcher creates a new concurrent block fetcher with production features
func NewConcurrentBlockFetcher(client BlockchainClient, chainName string, workerCount int) *ConcurrentBlockFetcher {
	// Create rate limiter - allows 10 requests per second
	rateLimiter := time.Tick(100 * time.Millisecond) // 1 request every 100ms = 10 req/sec

	cf := &ConcurrentBlockFetcher{
		client:      client,
		chainName:   chainName,
		workerCount: workerCount,
		rateLimiter: rateLimiter,
		shutdownChan: make(chan struct{}),
		gracefulShutdown: false,
	}

	// Initialize circuit breaker
	cf.circuitBreaker.state = CircuitClosed
	cf.stats.StartTime = time.Now()

	return cf
}

// STEP 1: GOROUTINES BASICS
// =========================

// DemoGoroutinesBasics shows the fundamental concepts of goroutines
func (cf *ConcurrentBlockFetcher) DemoGoroutinesBasics(ctx context.Context) {
	fmt.Println("🔥 Goroutines Basics Demo")
	fmt.Println("========================")

	// Example 1: Sequential execution (no goroutines)
	fmt.Println("\n1️⃣ Sequential Execution:")
	start := time.Now()
	cf.fetchSingleBlockDemo("0x164e198") // Latest block
	cf.fetchSingleBlockDemo("0x164e197") // Previous block
	cf.fetchSingleBlockDemo("0x164e196") // Another block
	fmt.Printf("Sequential took: %v\n", time.Since(start))

	// Example 2: Concurrent execution with goroutines
	fmt.Println("\n2️⃣ Concurrent Execution with Goroutines:")
	start = time.Now()

	// sync.WaitGroup waits for goroutines to complete
	var wg sync.WaitGroup

	// Start 3 goroutines
	blocks := []string{"0x164e198", "0x164e197", "0x164e196"}
	for _, blockNum := range blocks {
		wg.Add(1) // Tell WaitGroup we're starting a goroutine

		// go keyword starts a new goroutine
		go func(bn string) {
			defer wg.Done() // Tell WaitGroup this goroutine is done
			cf.fetchSingleBlockDemo(bn)
		}(blockNum) // Pass blockNum as parameter to avoid closure issues
	}

	wg.Wait() // Wait for all goroutines to complete
	fmt.Printf("Concurrent took: %v\n", time.Since(start))

	// Example 3: Understanding goroutine behavior
	fmt.Println("\n3️⃣ Goroutine Lifecycle:")
	cf.demoGoroutineLifecycle()
}

// fetchSingleBlockDemo simulates fetching a block (for demonstration)
func (cf *ConcurrentBlockFetcher) fetchSingleBlockDemo(blockNumber string) {
	fmt.Printf("  🔄 Fetching block %s... (goroutine started)\n", blockNumber)

	// Simulate network delay
	time.Sleep(500 * time.Millisecond)

	fmt.Printf("  ✅ Completed block %s (goroutine finished)\n", blockNumber)
}

// demoGoroutineLifecycle shows how goroutines start and finish
func (cf *ConcurrentBlockFetcher) demoGoroutineLifecycle() {
	var wg sync.WaitGroup

	// Create several goroutines with different work loads
	workLoads := []time.Duration{
		100 * time.Millisecond,
		300 * time.Millisecond,
		200 * time.Millisecond,
	}

	for i, workLoad := range workLoads {
		wg.Add(1)

		go func(id int, duration time.Duration) {
			defer wg.Done()

			fmt.Printf("  👷 Goroutine %d: Starting work (%v)\n", id, duration)
			time.Sleep(duration) // Simulate work
			fmt.Printf("  ✅ Goroutine %d: Finished work\n", id)
		}(i+1, workLoad)
	}

	fmt.Println("  🏁 All goroutines started, waiting for completion...")
	wg.Wait()
	fmt.Println("  🎉 All goroutines completed!")
}

// STEP 2: REAL BLOCKCHAIN FETCHING WITH GOROUTINES
// ================================================

// FetchBlocksSequential fetches blocks one by one (no concurrency)
// This is our baseline for performance comparison
func (cf *ConcurrentBlockFetcher) FetchBlocksSequential(ctx context.Context, fromBlock, toBlock uint64) ([]BlockData, error) {
	fmt.Printf("🐌 Sequential: Fetching blocks %d to %d on %s\n", fromBlock, toBlock, cf.chainName)

	start := time.Now()
	var blocks []BlockData

	for blockNum := fromBlock; blockNum <= toBlock; blockNum++ {
		// Check if context was cancelled
		select {
		case <-ctx.Done():
			return blocks, ctx.Err()
		default:
		}

		// Rate limiting
		<-cf.rateLimiter

		// Convert block number to hex (Ethereum uses hex numbers)
		blockHex := fmt.Sprintf("0x%x", blockNum)

		// Fetch the block using our existing client
		blockData := cf.fetchSingleBlock(ctx, blockHex)
		blocks = append(blocks, blockData)

		if blockData.Error != nil {
			fmt.Printf("  ❌ Block %d failed: %v\n", blockNum, blockData.Error)
		} else {
			fmt.Printf("  ✅ Block %d fetched\n", blockNum)
		}
	}

	duration := time.Since(start)
	fmt.Printf("🐌 Sequential completed in %v (%.2f blocks/sec)\n",
		duration, float64(toBlock-fromBlock+1)/duration.Seconds())

	return blocks, nil
}

// fetchSingleBlock fetches a single block using our existing client
func (cf *ConcurrentBlockFetcher) fetchSingleBlock(ctx context.Context, blockHex string) BlockData {
	startTime := time.Now()

	// Use our blockchain client interface (the one we built in Phase 2!)
	data, err := cf.client.GetBlockByNumber(ctx, blockHex, false) // false = don't include full transactions

	return BlockData{
		BlockNumber: blockHex,
		ChainName:   cf.chainName,
		Data:        data,
		FetchTime:   startTime,
		Error:       err,
	}
}

// STEP 2: CHANNELS FOR COMMUNICATION
// ==================================

// FetchBlocksConcurrentWithChannels demonstrates channels for goroutine communication
func (cf *ConcurrentBlockFetcher) FetchBlocksConcurrentWithChannels(ctx context.Context, fromBlock, toBlock uint64) ([]BlockData, error) {
	fmt.Printf("🚀 Concurrent: Fetching blocks %d to %d on %s with channels\n", fromBlock, toBlock, cf.chainName)

	start := time.Now()
	totalBlocks := int(toBlock - fromBlock + 1)

	// CHANNELS: Safe communication between goroutines
	// Think of channels as "pipes" that carry data

	// 1. Jobs channel - sends block numbers to workers
	jobs := make(chan uint64, totalBlocks) // Buffered channel

	// 2. Results channel - workers send back results
	results := make(chan BlockData, totalBlocks) // Buffered channel

	// 3. Start workers (goroutines that process jobs)
	var wg sync.WaitGroup
	for i := 0; i < cf.workerCount; i++ {
		wg.Add(1)
		go cf.blockWorker(ctx, i+1, jobs, results, &wg)
	}

	// 4. Send all block numbers to jobs channel
	go func() {
		defer close(jobs) // Close channel when done sending

		for blockNum := fromBlock; blockNum <= toBlock; blockNum++ {
			select {
			case jobs <- blockNum: // Send block number to workers
				// Successfully sent
			case <-ctx.Done():
				return // Context cancelled
			}
		}
		fmt.Println("  📤 All jobs sent to workers")
	}()

	// 5. Close results channel when all workers are done
	go func() {
		wg.Wait()        // Wait for all workers to finish
		close(results)   // Close results channel
		fmt.Println("  🏁 All workers finished")
	}()

	// 6. Collect all results from the results channel
	var blocks []BlockData
	for result := range results { // Read until channel is closed
		blocks = append(blocks, result)

		if result.Error != nil {
			fmt.Printf("  ❌ Block %s failed: %v\n", result.BlockNumber, result.Error)
		} else {
			fmt.Printf("  ✅ Block %s fetched by worker\n", result.BlockNumber)
		}
	}

	duration := time.Since(start)
	fmt.Printf("🚀 Concurrent completed in %v (%.2f blocks/sec)\n",
		duration, float64(totalBlocks)/duration.Seconds())

	return blocks, nil
}

// blockWorker is a goroutine that processes block numbers from the jobs channel
func (cf *ConcurrentBlockFetcher) blockWorker(ctx context.Context, workerID int, jobs <-chan uint64, results chan<- BlockData, wg *sync.WaitGroup) {
	defer wg.Done() // Signal that this worker is done when function exits

	fmt.Printf("  👷 Worker %d started\n", workerID)

	// Read jobs from the jobs channel until it's closed
	for blockNum := range jobs {
		// Check if context was cancelled
		select {
		case <-ctx.Done():
			// Send error result and exit
			results <- BlockData{
				BlockNumber: fmt.Sprintf("0x%x", blockNum),
				ChainName:   cf.chainName,
				Error:       ctx.Err(),
				FetchTime:   time.Now(),
			}
			fmt.Printf("  👷 Worker %d cancelled\n", workerID)
			return
		default:
		}

		// Rate limiting per worker
		<-cf.rateLimiter

		// Convert to hex and fetch block
		blockHex := fmt.Sprintf("0x%x", blockNum)
		blockData := cf.fetchSingleBlock(ctx, blockHex)

		// Send result to results channel
		results <- blockData
	}

	fmt.Printf("  👷 Worker %d finished\n", workerID)
}

// DemoChannelsBasics shows the fundamental concepts of channels
func (cf *ConcurrentBlockFetcher) DemoChannelsBasics() {
	fmt.Println("\n🔄 Channels Basics Demo")
	fmt.Println("======================")

	// Example 1: Unbuffered channel (synchronous)
	fmt.Println("\n1️⃣ Unbuffered Channel:")
	unbufferedChan := make(chan string) // No buffer

	go func() {
		fmt.Println("  Goroutine: Sending message...")
		unbufferedChan <- "Hello from goroutine!" // Blocks until received
		fmt.Println("  Goroutine: Message sent!")
	}()

	fmt.Println("  Main: Waiting for message...")
	message := <-unbufferedChan // Blocks until message available
	fmt.Printf("  Main: Received: %s\n", message)

	// Example 2: Buffered channel (asynchronous)
	fmt.Println("\n2️⃣ Buffered Channel:")
	bufferedChan := make(chan int, 3) // Buffer size 3

	// Send 3 messages without blocking
	bufferedChan <- 1
	bufferedChan <- 2
	bufferedChan <- 3
	fmt.Println("  Sent 3 messages to buffered channel (no blocking)")

	// Receive all messages
	for i := 0; i < 3; i++ {
		msg := <-bufferedChan
		fmt.Printf("  Received: %d\n", msg)
	}

	// Example 3: Channel directions (send-only, receive-only)
	fmt.Println("\n3️⃣ Channel Directions:")
	cf.demoChannelDirections()

	// Example 4: Select statement (non-blocking operations)
	fmt.Println("\n4️⃣ Select Statement:")
	cf.demoSelectStatement()
}

// demoChannelDirections shows send-only and receive-only channels
func (cf *ConcurrentBlockFetcher) demoChannelDirections() {
	ch := make(chan string, 2)

	// Function that only sends to channel
	sender := func(ch chan<- string) { // chan<- = send-only
		ch <- "Message 1"
		ch <- "Message 2"
		close(ch)
		fmt.Println("  Sender: Messages sent and channel closed")
	}

	// Function that only receives from channel
	receiver := func(ch <-chan string) { // <-chan = receive-only
		for msg := range ch { // Range over channel until closed
			fmt.Printf("  Receiver: Got %s\n", msg)
		}
	}

	go sender(ch)
	receiver(ch) // This blocks until all messages received
}

// demoSelectStatement shows non-blocking channel operations
func (cf *ConcurrentBlockFetcher) demoSelectStatement() {
	ch1 := make(chan string, 1)
	ch2 := make(chan string, 1)

	// Send to both channels with delay
	go func() {
		time.Sleep(100 * time.Millisecond)
		ch1 <- "from channel 1"
	}()

	go func() {
		time.Sleep(200 * time.Millisecond)
		ch2 <- "from channel 2"
	}()

	// Select waits for first available channel
	for i := 0; i < 2; i++ {
		select {
		case msg1 := <-ch1:
			fmt.Printf("  Select: Received %s\n", msg1)
		case msg2 := <-ch2:
			fmt.Printf("  Select: Received %s\n", msg2)
		case <-time.After(300 * time.Millisecond):
			fmt.Println("  Select: Timeout!")
		}
	}
}

// PRODUCTION-READY WORKER POOL IMPLEMENTATION
// ==========================================

// FetchBlocksWithAdvancedPool demonstrates production-ready concurrent fetching
func (cf *ConcurrentBlockFetcher) FetchBlocksWithAdvancedPool(ctx context.Context, fromBlock, toBlock uint64) ([]BlockData, error) {
	fmt.Printf("⚡ Advanced Pool: Fetching blocks %d to %d on %s\n", fromBlock, toBlock, cf.chainName)

	start := time.Now()
	totalBlocks := int(toBlock - fromBlock + 1)

	// Create context with cancellation for graceful shutdown
	workerCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	// CHANNELS: Advanced worker pool communication
	jobs := make(chan uint64, totalBlocks)
	results := make(chan BlockData, totalBlocks)
	errorChan := make(chan error, cf.workerCount) // Error aggregation
	shutdownSig := make(chan struct{})            // Shutdown signal

	// WORKER POOL: Start workers with advanced features
	var wg sync.WaitGroup
	for i := 0; i < cf.workerCount; i++ {
		wg.Add(1)
		go cf.advancedWorker(workerCtx, i+1, jobs, results, errorChan, &wg)
	}

	// JOB DISPATCHER: Send jobs with circuit breaker check
	go func() {
		defer close(jobs)
		for blockNum := fromBlock; blockNum <= toBlock; blockNum++ {
			// Check circuit breaker before sending job
			if !cf.isCircuitOpen() {
				select {
				case jobs <- blockNum:
				case <-workerCtx.Done():
					return
				case <-cf.shutdownChan:
					fmt.Println("  🛑 Job dispatcher received shutdown signal")
					return
				}
			} else {
				fmt.Printf("  ⚠️  Circuit breaker open, skipping block %d\n", blockNum)
				// Send error result for skipped block
				results <- BlockData{
					BlockNumber: fmt.Sprintf("0x%x", blockNum),
					ChainName:   cf.chainName,
					Error:       fmt.Errorf("circuit breaker open"),
					FetchTime:   time.Now(),
				}
			}
		}
		fmt.Println("  📤 All jobs sent (or circuit breaker triggered)")
	}()

	// SHUTDOWN COORDINATOR: Handle graceful shutdown
	go func() {
		wg.Wait()
		close(results)
		close(shutdownSig)
		fmt.Println("  🏁 All workers finished gracefully")
	}()

	// RESULT COLLECTOR: Collect results with timeout
	var blocks []BlockData
	timeout := time.After(30 * time.Second) // Max 30 seconds for all blocks

	collectionLoop:
	for {
		select {
		case result, ok := <-results:
			if !ok {
				break collectionLoop // Results channel closed
			}
			blocks = append(blocks, result)
			cf.updateStats(result)

			if result.Error != nil {
				fmt.Printf("  ❌ Block %s failed: %v\n", result.BlockNumber, result.Error)
				cf.recordFailure()
			} else {
				fmt.Printf("  ✅ Block %s fetched\n", result.BlockNumber)
				cf.recordSuccess()
			}

		case err := <-errorChan:
			fmt.Printf("  🚨 Worker error: %v\n", err)

		case <-timeout:
			fmt.Println("  ⏰ Timeout reached, stopping collection")
			cancel() // Cancel all workers
			break collectionLoop

		case <-shutdownSig:
			fmt.Println("  ✅ Graceful shutdown completed")
			break collectionLoop
		}
	}

	duration := time.Since(start)
	fmt.Printf("⚡ Advanced Pool completed in %v (%.2f blocks/sec)\n",
		duration, float64(len(blocks))/duration.Seconds())

	// Print performance stats
	cf.printStats()

	return blocks, nil
}

// advancedWorker is a production-ready worker with error handling and monitoring
func (cf *ConcurrentBlockFetcher) advancedWorker(ctx context.Context, workerID int, jobs <-chan uint64, results chan<- BlockData, errors chan<- error, wg *sync.WaitGroup) {
	defer wg.Done()

	fmt.Printf("  👷 Advanced Worker %d started\n", workerID)
	workerStart := time.Now()
	jobsProcessed := 0

	for {
		select {
		case blockNum, ok := <-jobs:
			if !ok {
				// Jobs channel closed, worker should exit
				fmt.Printf("  👷 Worker %d finished after %v (processed %d jobs)\n",
					workerID, time.Since(workerStart), jobsProcessed)
				return
			}

			// Process the job
			cf.processJobWithRetry(ctx, workerID, blockNum, results, errors)
			jobsProcessed++

		case <-ctx.Done():
			// Context cancelled
			fmt.Printf("  👷 Worker %d cancelled after %v\n", workerID, time.Since(workerStart))
			return

		case <-cf.shutdownChan:
			// Graceful shutdown requested
			fmt.Printf("  👷 Worker %d shutdown requested\n", workerID)
			return
		}
	}
}

// processJobWithRetry processes a single job with retry logic
func (cf *ConcurrentBlockFetcher) processJobWithRetry(ctx context.Context, workerID int, blockNum uint64, results chan<- BlockData, errors chan<- error) {
	maxRetries := 3
	retryDelay := 100 * time.Millisecond

	for attempt := 1; attempt <= maxRetries; attempt++ {
		// Check circuit breaker
		if cf.isCircuitOpen() {
			results <- BlockData{
				BlockNumber: fmt.Sprintf("0x%x", blockNum),
				ChainName:   cf.chainName,
				Error:       fmt.Errorf("circuit breaker open on attempt %d", attempt),
				FetchTime:   time.Now(),
			}
			return
		}

		// Rate limiting per worker
		select {
		case <-cf.rateLimiter:
			// Rate limit satisfied
		case <-ctx.Done():
			// Context cancelled during rate limiting
			return
		}

		// Fetch block
		blockHex := fmt.Sprintf("0x%x", blockNum)
		blockData := cf.fetchSingleBlock(ctx, blockHex)

		if blockData.Error == nil {
			// Success - send result and return
			results <- blockData
			return
		}

		// Failure - check if we should retry
		if attempt < maxRetries {
			fmt.Printf("  🔄 Worker %d: Block %d failed (attempt %d/%d), retrying...\n",
				workerID, blockNum, attempt, maxRetries)

			// Exponential backoff
			backoffDuration := time.Duration(attempt) * retryDelay
			select {
			case <-time.After(backoffDuration):
				// Continue to next attempt
			case <-ctx.Done():
				// Context cancelled during backoff
				return
			}
		} else {
			// All retries exhausted
			fmt.Printf("  💥 Worker %d: Block %d failed after %d attempts\n",
				workerID, blockNum, maxRetries)
			results <- blockData // Send the failed result
			errors <- fmt.Errorf("worker %d: block %d failed after %d attempts: %v",
				workerID, blockNum, maxRetries, blockData.Error)
			return
		}
	}
}

// CIRCUIT BREAKER IMPLEMENTATION
// ==============================

// isCircuitOpen checks if circuit breaker should prevent requests
func (cf *ConcurrentBlockFetcher) isCircuitOpen() bool {
	cf.circuitBreaker.mutex.RLock()
	defer cf.circuitBreaker.mutex.RUnlock()

	switch cf.circuitBreaker.state {
	case CircuitClosed:
		return false
	case CircuitOpen:
		// Check if we should transition to half-open
		if time.Since(cf.circuitBreaker.lastFailure) > 5*time.Second {
			cf.circuitBreaker.mutex.RUnlock()
			cf.circuitBreaker.mutex.Lock()
			cf.circuitBreaker.state = CircuitHalfOpen
			cf.circuitBreaker.mutex.Unlock()
			cf.circuitBreaker.mutex.RLock()
			fmt.Println("  🔄 Circuit breaker: OPEN → HALF-OPEN")
			return false
		}
		return true
	case CircuitHalfOpen:
		return false
	default:
		return false
	}
}

// recordFailure records a failure for circuit breaker logic
func (cf *ConcurrentBlockFetcher) recordFailure() {
	cf.circuitBreaker.mutex.Lock()
	defer cf.circuitBreaker.mutex.Unlock()

	atomic.AddInt64(&cf.circuitBreaker.failureCount, 1)
	cf.circuitBreaker.lastFailure = time.Now()

	// Open circuit if too many failures
	if cf.circuitBreaker.failureCount >= 5 && cf.circuitBreaker.state == CircuitClosed {
		cf.circuitBreaker.state = CircuitOpen
		fmt.Println("  🚨 Circuit breaker: CLOSED → OPEN (too many failures)")
	} else if cf.circuitBreaker.state == CircuitHalfOpen {
		cf.circuitBreaker.state = CircuitOpen
		fmt.Println("  🚨 Circuit breaker: HALF-OPEN → OPEN (failure in test)")
	}
}

// recordSuccess records a success for circuit breaker logic
func (cf *ConcurrentBlockFetcher) recordSuccess() {
	cf.circuitBreaker.mutex.Lock()
	defer cf.circuitBreaker.mutex.Unlock()

	if cf.circuitBreaker.state == CircuitHalfOpen {
		cf.circuitBreaker.state = CircuitClosed
		atomic.StoreInt64(&cf.circuitBreaker.failureCount, 0)
		fmt.Println("  ✅ Circuit breaker: HALF-OPEN → CLOSED (success confirmed)")
	}
}

// MONITORING AND STATS
// ===================

// updateStats updates worker performance statistics
func (cf *ConcurrentBlockFetcher) updateStats(result BlockData) {
	atomic.AddInt64(&cf.stats.TotalJobs, 1)
	if result.Error == nil {
		atomic.AddInt64(&cf.stats.SuccessfulJobs, 1)
	} else {
		atomic.AddInt64(&cf.stats.FailedJobs, 1)
	}
}

// printStats prints performance statistics
func (cf *ConcurrentBlockFetcher) printStats() {
	uptime := time.Since(cf.stats.StartTime)
	totalJobs := atomic.LoadInt64(&cf.stats.TotalJobs)
	successfulJobs := atomic.LoadInt64(&cf.stats.SuccessfulJobs)
	failedJobs := atomic.LoadInt64(&cf.stats.FailedJobs)

	fmt.Println("\n📊 PERFORMANCE STATISTICS:")
	fmt.Printf("  Uptime: %v\n", uptime)
	fmt.Printf("  Total Jobs: %d\n", totalJobs)
	fmt.Printf("  Successful: %d (%.1f%%)\n", successfulJobs, float64(successfulJobs)/float64(totalJobs)*100)
	fmt.Printf("  Failed: %d (%.1f%%)\n", failedJobs, float64(failedJobs)/float64(totalJobs)*100)
	fmt.Printf("  Throughput: %.2f jobs/sec\n", float64(totalJobs)/uptime.Seconds())

	cf.circuitBreaker.mutex.RLock()
	state := cf.circuitBreaker.state
	failureCount := atomic.LoadInt64(&cf.circuitBreaker.failureCount)
	cf.circuitBreaker.mutex.RUnlock()

	stateStr := "CLOSED"
	if state == CircuitOpen {
		stateStr = "OPEN"
	} else if state == CircuitHalfOpen {
		stateStr = "HALF-OPEN"
	}
	fmt.Printf("  Circuit Breaker: %s (failures: %d)\n", stateStr, failureCount)
}

// GRACEFUL SHUTDOWN
// ================

// Shutdown initiates graceful shutdown of the worker pool
func (cf *ConcurrentBlockFetcher) Shutdown() {
	if !cf.gracefulShutdown {
		cf.gracefulShutdown = true
		close(cf.shutdownChan)
		fmt.Println("🛑 Graceful shutdown initiated")
	}
}

/*
🔍 PRODUCTION WORKER POOL FEATURES:

1. **CIRCUIT BREAKER**:
   • Prevents cascading failures
   • CLOSED → OPEN → HALF-OPEN → CLOSED states
   • Automatic recovery with test requests

2. **RETRY LOGIC**:
   • Exponential backoff for failed requests
   • Configurable retry attempts
   • Context-aware cancellation

3. **GRACEFUL SHUTDOWN**:
   • Clean worker termination
   • Resource cleanup
   • Signal coordination

4. **MONITORING & METRICS**:
   • Real-time performance stats
   • Success/failure rate tracking
   • Throughput measurement

5. **ERROR AGGREGATION**:
   • Centralized error handling
   • Worker-specific error reporting
   • Failure pattern detection

6. **TIMEOUT PROTECTION**:
   • Overall operation timeout
   • Per-request timeout via context
   • Prevents hanging operations

NEXT: Performance testing to compare all approaches!
*/