// Package main demonstrates concurrent block processing with worker pools
// This shows how to process historical blockchain data efficiently
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strconv"
	"time"

	"indexer-go/internal/blockchain"
	"indexer-go/internal/config"
	"indexer-go/internal/database"
	"indexer-go/internal/indexer"

	"github.com/ethereum/go-ethereum/common"
)

func main() {
	fmt.Println("⚡ Phase 6: Concurrent Block Processing with Worker Pools")
	fmt.Println("======================================================")

	// Parse command line arguments
	if len(os.Args) < 4 {
		fmt.Println("Usage: go run main.go <chain_name> <from_block> <to_block> [num_workers]")
		fmt.Println("")
		fmt.Println("Examples:")
		fmt.Println("  go run examples/test-concurrent-indexer/main.go ethereum 23415000 23415100")
		fmt.Println("  go run examples/test-concurrent-indexer/main.go polygon 76745000 76745050 8")
		fmt.Println("  go run examples/test-concurrent-indexer/main.go bsc 62012000 62012020 4")
		os.Exit(1)
	}

	chainName := os.Args[1]
	fromBlock, err := strconv.ParseUint(os.Args[2], 10, 64)
	if err != nil {
		log.Fatalf("Invalid from_block: %v", err)
	}

	toBlock, err := strconv.ParseUint(os.Args[3], 10, 64)
	if err != nil {
		log.Fatalf("Invalid to_block: %v", err)
	}

	// Default to 4 workers, but allow override
	numWorkers := 4
	if len(os.Args) > 4 {
		numWorkers, err = strconv.Atoi(os.Args[4])
		if err != nil {
			log.Fatalf("Invalid num_workers: %v", err)
		}
	}

	// Validate block range
	if fromBlock > toBlock {
		log.Fatal("from_block must be <= to_block")
	}

	blockCount := toBlock - fromBlock + 1
	fmt.Printf("🎯 Target: Process %d blocks (%d-%d) on %s with %d workers\n",
		blockCount, fromBlock, toBlock, chainName, numWorkers)

	// Load configuration
	cfg := config.NewConfig()
	if err := cfg.LoadFromEnv(); err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Connect to database
	fmt.Println("🔌 Connecting to database...")
	dbClient, err := database.NewClient(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer dbClient.Close()

	// Test database connection
	ctx := context.Background()
	if err := dbClient.Health(ctx); err != nil {
		log.Fatalf("Database health check failed: %v", err)
	}
	fmt.Println("✅ Database connection healthy")

	// Get chain configuration
	chainConfig, err := cfg.GetChain(chainName)
	if err != nil {
		log.Fatalf("Failed to get chain config for %s: %v", chainName, err)
	}

	// Create Ethereum client
	fmt.Printf("🔗 Connecting to %s blockchain...\n", chainName)
	ethClient, err := blockchain.NewEthereumClient(chainConfig)
	if err != nil {
		log.Fatalf("Failed to create Ethereum client: %v", err)
	}
	defer ethClient.Close()

	// Check connection health
	health := ethClient.CheckHealth(ctx)
	if !health.IsConnected {
		log.Fatalf("Blockchain connection unhealthy: %s", health.ErrorMessage)
	}
	fmt.Printf("✅ %s\n", blockchain.FormatHealth(health))

	// Get chain from database to get chain ID
	chain, err := dbClient.GetChainByName(ctx, chainName)
	if err != nil {
		log.Fatalf("Failed to get chain from database: %v", err)
	}

	// Get USDT contract address for this chain
	currencies, err := dbClient.GetCurrenciesByChain(ctx, chain.ID)
	if err != nil {
		log.Fatalf("Failed to get currencies: %v", err)
	}

	var usdtAddress common.Address
	for _, currency := range currencies {
		if currency.Symbol == "USDT" {
			usdtAddress = common.HexToAddress(currency.ContractAddress)
			break
		}
	}

	if usdtAddress == (common.Address{}) {
		log.Fatal("USDT contract address not found in database")
	}

	fmt.Printf("📋 Monitoring USDT transfers on contract: %s\n", usdtAddress.Hex())

	// Configure concurrent indexer
	indexerConfig := indexer.IndexerConfig{
		NumWorkers:   numWorkers,
		RateLimit:    200 * time.Millisecond, // 5 requests per second
		BatchSize:    10,                     // Process 10 blocks per batch
		ContractAddr: usdtAddress,
	}

	// Estimate processing time
	estimatedTime := time.Duration(blockCount) * indexerConfig.RateLimit / time.Duration(numWorkers)
	fmt.Printf("⏱️  Estimated processing time: %v\n", estimatedTime.Round(time.Second))

	// Create concurrent indexer
	concurrentIndexer := indexer.NewConcurrentIndexer(
		ethClient,
		dbClient,
		int(chain.ID),
		chainName,
		indexerConfig,
	)

	// Start processing
	startTime := time.Now()
	fmt.Printf("\n🚀 Starting concurrent processing at %s\n", startTime.Format("15:04:05"))

	// Create context with timeout (generous timeout for demo)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	// Process the block range
	err = concurrentIndexer.ProcessBlockRange(ctx, fromBlock, toBlock, usdtAddress)
	if err != nil {
		log.Fatalf("Failed to process block range: %v", err)
	}

	// Calculate actual processing time
	actualTime := time.Since(startTime)
	fmt.Printf("\n🎉 Processing completed in %v\n", actualTime.Round(time.Millisecond))

	// Performance metrics
	fmt.Println("\n⚡ Performance Metrics:")
	fmt.Printf("   Blocks per second: %.2f\n", float64(blockCount)/actualTime.Seconds())
	fmt.Printf("   Average time per block: %v\n", actualTime/time.Duration(blockCount))

	if actualTime < estimatedTime {
		speedup := float64(estimatedTime) / float64(actualTime)
		fmt.Printf("   Speedup achieved: %.1fx faster than estimated!\n", speedup)
	}

	// Final statistics
	blocks, payments, errors := concurrentIndexer.GetStatistics()
	fmt.Println("\n📈 Final Results:")
	fmt.Printf("   Total blocks processed: %d\n", blocks)
	fmt.Printf("   Total payments found: %d\n", payments)
	fmt.Printf("   Total errors: %d\n", errors)

	if payments > 0 {
		fmt.Printf("   💰 Average payment value per block: %.2f payments/block\n",
			float64(payments)/float64(blocks))
	}

	// Check last processed block in database
	lastBlock, err := dbClient.GetLastProcessedBlock(ctx, int(chain.ID))
	if err != nil {
		log.Printf("Warning: Could not get last processed block: %v", err)
	} else {
		fmt.Printf("   📝 Database last processed block: %d\n", lastBlock)
	}

	fmt.Println("\n✅ Concurrent block processing demo complete!")
}

/*
🎯 PHASE 6 KEY CONCEPTS DEMONSTRATED:

1. **Command Line Processing**:
   - Parse multiple arguments for flexibility
   - Provide helpful usage information
   - Validate input parameters

2. **Worker Pool Configuration**:
   - Configurable number of workers
   - Rate limiting to respect RPC endpoints
   - Batch size optimization

3. **Performance Monitoring**:
   - Time estimation vs actual performance
   - Blocks per second metrics
   - Speedup calculations

4. **Production Patterns**:
   - Timeout contexts for long operations
   - Error handling and recovery
   - Database state tracking
   - Resource cleanup

5. **Scalability Demonstration**:
   - Process historical data efficiently
   - Handle large block ranges
   - Concurrent payment detection

USAGE EXAMPLES:

# Process 100 Ethereum blocks with 4 workers
go run examples/test-concurrent-indexer/main.go ethereum 23415000 23415100

# Process 50 Polygon blocks with 8 workers (faster)
go run examples/test-concurrent-indexer/main.go polygon 76745000 76745050 8

# Process 20 BSC blocks with 4 workers (conservative)
go run examples/test-concurrent-indexer/main.go bsc 62012000 62012020 4

This demonstrates how to scale blockchain indexing for production workloads!
*/