// Package client - concurrent operations for blockchain clients
// This demonstrates Go's concurrency patterns with goroutines and channels
package client

import (
	"context"
	"fmt"
	"sync"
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

// ConcurrentBlockFetcher handles concurrent block fetching operations
// This demonstrates the worker pool pattern in Go
type ConcurrentBlockFetcher struct {
	client      BlockchainClient // Interface - works with any blockchain client
	chainName   string
	workerCount int              // Number of concurrent workers
	rateLimiter <-chan time.Time // Rate limiting channel
}

// NewConcurrentBlockFetcher creates a new concurrent block fetcher
func NewConcurrentBlockFetcher(client BlockchainClient, chainName string, workerCount int) *ConcurrentBlockFetcher {
	// Create rate limiter - allows 10 requests per second
	rateLimiter := time.Tick(100 * time.Millisecond) // 1 request every 100ms = 10 req/sec

	return &ConcurrentBlockFetcher{
		client:      client,
		chainName:   chainName,
		workerCount: workerCount,
		rateLimiter: rateLimiter,
	}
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

/*
🔍 KEY CHANNELS CONCEPTS DEMONSTRATED:

1. **CHANNEL TYPES**:
   • make(chan Type) - unbuffered channel (synchronous)
   • make(chan Type, size) - buffered channel (asynchronous)
   • chan<- Type - send-only channel
   • <-chan Type - receive-only channel

2. **CHANNEL OPERATIONS**:
   • ch <- value - send to channel (blocks if unbuffered/full)
   • value := <-ch - receive from channel (blocks until available)
   • close(ch) - close channel (no more sends, receives get zero value)
   • for v := range ch - read until channel closed

3. **BUFFERED vs UNBUFFERED**:
   • Unbuffered: Synchronous, sender blocks until receiver ready
   • Buffered: Asynchronous, sender only blocks when buffer full

4. **SELECT STATEMENT**:
   • Non-blocking channel operations
   • Wait for first available channel
   • Timeout support with time.After()

5. **WORKER POOL PATTERN**:
   • Jobs channel distributes work
   • Results channel collects outputs
   • Multiple workers process concurrently

6. **PRODUCTION BENEFITS**:
   • Safe data sharing between goroutines
   • No race conditions
   • Clean shutdown with channel closing
   • Backpressure control with buffered channels

NEXT: We'll build a complete worker pool implementation!
*/