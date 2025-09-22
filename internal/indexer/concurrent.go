// Package indexer provides concurrent block processing with worker pools
// This handles historical data processing and high-throughput scenarios
package indexer

import (
	"context"
	"fmt"
	"log"
	"sync"
	"sync/atomic"
	"time"

	"indexer-go/internal/blockchain"
	"indexer-go/internal/database"
	"indexer-go/internal/payment"

	"github.com/ethereum/go-ethereum/common"
)

// ConcurrentIndexer handles parallel block processing with worker pools
type ConcurrentIndexer struct {
	ethClient    *blockchain.EthereumClient
	db           *database.Client
	detector     *payment.PaymentDetector
	chainID      int
	chainName    string

	// Configuration
	numWorkers   int
	rateLimiter  <-chan time.Time
	batchSize    uint64

	// Statistics
	blocksProcessed int64
	paymentsFound   int64
	errors          int64
}

// IndexerConfig configures the concurrent indexer
type IndexerConfig struct {
	NumWorkers     int           // Number of worker goroutines
	RateLimit      time.Duration // Rate limit between requests
	BatchSize      uint64        // Number of blocks to process in each batch
	ContractAddr   common.Address // USDT contract address to monitor
}

// BlockJob represents a block processing job
type BlockJob struct {
	BlockNumber uint64
	ChainID     int
	Contract    common.Address
}

// BlockResult represents the result of processing a block
type BlockResult struct {
	BlockNumber   uint64
	PaymentsFound int
	Error         error
	ProcessTime   time.Duration
}

// NewConcurrentIndexer creates a new concurrent block indexer
func NewConcurrentIndexer(
	ethClient *blockchain.EthereumClient,
	db *database.Client,
	chainID int,
	chainName string,
	config IndexerConfig,
) *ConcurrentIndexer {

	// Create rate limiter - allows one request per rate limit period
	rateLimiter := time.Tick(config.RateLimit)

	// Create payment detector
	detector := payment.NewPaymentDetector(db)

	return &ConcurrentIndexer{
		ethClient:   ethClient,
		db:          db,
		detector:    detector,
		chainID:     chainID,
		chainName:   chainName,
		numWorkers:  config.NumWorkers,
		rateLimiter: rateLimiter,
		batchSize:   config.BatchSize,
	}
}

// ProcessBlockRange processes a range of blocks concurrently
func (ci *ConcurrentIndexer) ProcessBlockRange(
	ctx context.Context,
	fromBlock, toBlock uint64,
	contractAddr common.Address,
) error {

	log.Printf("🔄 Starting concurrent processing: blocks %d-%d on %s",
		fromBlock, toBlock, ci.chainName)
	log.Printf("⚙️  Configuration: %d workers, batch size %d",
		ci.numWorkers, ci.batchSize)

	// Create channels for job distribution
	jobs := make(chan BlockJob, ci.numWorkers*2) // Buffer for smooth flow
	results := make(chan BlockResult, ci.numWorkers*2)

	// Start worker pool
	var wg sync.WaitGroup
	for i := 0; i < ci.numWorkers; i++ {
		wg.Add(1)
		go ci.worker(ctx, i+1, jobs, results, &wg)
	}

	// Start result collector
	var collectorWG sync.WaitGroup
	collectorWG.Add(1)
	go ci.resultCollector(ctx, results, &collectorWG)

	// Generate jobs
	totalBlocks := toBlock - fromBlock + 1
	jobCount := int64(0)

	for blockNum := fromBlock; blockNum <= toBlock; blockNum++ {
		select {
		case jobs <- BlockJob{
			BlockNumber: blockNum,
			ChainID:     ci.chainID,
			Contract:    contractAddr,
		}:
			atomic.AddInt64(&jobCount, 1)
		case <-ctx.Done():
			log.Println("🛑 Context cancelled, stopping job generation")
			close(jobs)
			wg.Wait()
			close(results)
			collectorWG.Wait()
			return ctx.Err()
		}
	}

	// Close jobs channel and wait for workers to finish
	close(jobs)
	log.Printf("📋 Generated %d jobs for %d blocks", jobCount, totalBlocks)

	// Wait for all workers to complete
	wg.Wait()
	log.Println("👷 All workers completed")

	// Close results and wait for collector
	close(results)
	collectorWG.Wait()

	// Print final statistics
	ci.printStatistics(totalBlocks)

	return nil
}

// worker processes blocks from the jobs channel
func (ci *ConcurrentIndexer) worker(
	ctx context.Context,
	workerID int,
	jobs <-chan BlockJob,
	results chan<- BlockResult,
	wg *sync.WaitGroup,
) {
	defer wg.Done()

	log.Printf("👷 Worker %d started", workerID)

	for {
		select {
		case job, ok := <-jobs:
			if !ok {
				log.Printf("👷 Worker %d finished (no more jobs)", workerID)
				return
			}

			// Rate limiting - wait for permission to make request
			select {
			case <-ci.rateLimiter:
				// Permission granted, proceed
			case <-ctx.Done():
				log.Printf("👷 Worker %d cancelled", workerID)
				return
			}

			// Process the block
			result := ci.processBlock(ctx, job, workerID)

			// Send result
			select {
			case results <- result:
			case <-ctx.Done():
				log.Printf("👷 Worker %d cancelled while sending result", workerID)
				return
			}

		case <-ctx.Done():
			log.Printf("👷 Worker %d cancelled", workerID)
			return
		}
	}
}

// processBlock processes a single block and detects payments
func (ci *ConcurrentIndexer) processBlock(
	ctx context.Context,
	job BlockJob,
	workerID int,
) BlockResult {

	startTime := time.Now()

	// Get Transfer events for this block
	blockRange := blockchain.BlockRange{
		From: job.BlockNumber,
		To:   job.BlockNumber,
	}

	events, err := ci.ethClient.GetTransferEventsInRange(
		ctx,
		job.Contract,
		blockRange,
	)

	if err != nil {
		atomic.AddInt64(&ci.errors, 1)
		return BlockResult{
			BlockNumber: job.BlockNumber,
			Error:       fmt.Errorf("worker %d failed to get events for block %d: %w",
				workerID, job.BlockNumber, err),
			ProcessTime: time.Since(startTime),
		}
	}

	paymentsFound := 0

	// Process each Transfer event
	for _, event := range events {
		// Check if this is a payment to a watched address
		result := ci.detector.ProcessTransferEvent(ctx, event)

		if result.Detected {
			// Store the payment
			err := ci.detector.StorePayment(ctx, result.Payment)
			if err != nil {
				log.Printf("⚠️  Worker %d failed to store payment: %v", workerID, err)
				atomic.AddInt64(&ci.errors, 1)
			} else {
				paymentsFound++
			}
		}
	}

	// Update statistics
	atomic.AddInt64(&ci.blocksProcessed, 1)
	atomic.AddInt64(&ci.paymentsFound, int64(paymentsFound))

	// Mark block as processed in database
	processedBlock := database.ProcessedBlock{
		ChainID:       ci.chainID,
		BlockNumber:   int64(job.BlockNumber),
		BlockHash:     "", // We'd get this from the actual block if needed
		Timestamp:     time.Now(),
		PaymentsFound: paymentsFound,
	}

	err = ci.db.MarkBlockProcessed(ctx, processedBlock)
	if err != nil {
		log.Printf("⚠️  Worker %d failed to mark block %d as processed: %v",
			workerID, job.BlockNumber, err)
		atomic.AddInt64(&ci.errors, 1)
	}

	return BlockResult{
		BlockNumber:   job.BlockNumber,
		PaymentsFound: paymentsFound,
		ProcessTime:   time.Since(startTime),
	}
}

// resultCollector collects and logs results from workers
func (ci *ConcurrentIndexer) resultCollector(
	ctx context.Context,
	results <-chan BlockResult,
	wg *sync.WaitGroup,
) {
	defer wg.Done()

	log.Println("📊 Result collector started")

	lastLogTime := time.Now()
	logInterval := 10 * time.Second

	for {
		select {
		case result, ok := <-results:
			if !ok {
				log.Println("📊 Result collector finished")
				return
			}

			if result.Error != nil {
				log.Printf("❌ Block %d failed: %v", result.BlockNumber, result.Error)
			} else if result.PaymentsFound > 0 {
				log.Printf("💰 Block %d: %d payments found (%.2fs)",
					result.BlockNumber, result.PaymentsFound, result.ProcessTime.Seconds())
			}

			// Periodic progress logging
			if time.Since(lastLogTime) >= logInterval {
				ci.logProgress()
				lastLogTime = time.Now()
			}

		case <-ctx.Done():
			log.Println("📊 Result collector cancelled")
			return
		}
	}
}

// logProgress logs current processing statistics
func (ci *ConcurrentIndexer) logProgress() {
	blocks := atomic.LoadInt64(&ci.blocksProcessed)
	payments := atomic.LoadInt64(&ci.paymentsFound)
	errors := atomic.LoadInt64(&ci.errors)

	log.Printf("📈 Progress: %d blocks, %d payments, %d errors",
		blocks, payments, errors)
}

// printStatistics prints final processing statistics
func (ci *ConcurrentIndexer) printStatistics(totalBlocks uint64) {
	blocks := atomic.LoadInt64(&ci.blocksProcessed)
	payments := atomic.LoadInt64(&ci.paymentsFound)
	errors := atomic.LoadInt64(&ci.errors)

	fmt.Println("\n📊 Final Statistics:")
	fmt.Printf("   Blocks processed: %d/%d\n", blocks, totalBlocks)
	fmt.Printf("   Payments found: %d\n", payments)
	fmt.Printf("   Errors: %d\n", errors)

	if blocks > 0 {
		fmt.Printf("   Payment rate: %.2f payments/block\n", float64(payments)/float64(blocks))
	}

	if errors > 0 {
		fmt.Printf("   Error rate: %.2f%%\n", float64(errors)/float64(blocks)*100)
	}
}

// GetStatistics returns current processing statistics
func (ci *ConcurrentIndexer) GetStatistics() (blocksProcessed, paymentsFound, errors int64) {
	return atomic.LoadInt64(&ci.blocksProcessed),
		   atomic.LoadInt64(&ci.paymentsFound),
		   atomic.LoadInt64(&ci.errors)
}

/*
🎯 KEY CONCEPTS DEMONSTRATED:

1. **Worker Pool Pattern**:
   - Multiple goroutines processing jobs from shared channel
   - Coordinated with sync.WaitGroup
   - Graceful shutdown with context cancellation

2. **Rate Limiting**:
   - time.Tick() creates rate limiter channel
   - Workers wait for permission before making requests
   - Prevents overwhelming RPC endpoints

3. **Concurrent Statistics**:
   - atomic package for safe counter updates
   - Multiple goroutines updating shared state
   - Real-time progress monitoring

4. **Channel Patterns**:
   - Buffered channels for smooth job distribution
   - Producer-consumer pattern with multiple consumers
   - Proper channel closing and cleanup

5. **Production Patterns**:
   - Error handling and recovery
   - Progress logging and monitoring
   - Configurable worker count and batch sizes
   - Database integration for state tracking

NEXT: We'll create a demo that processes historical blocks concurrently!
*/