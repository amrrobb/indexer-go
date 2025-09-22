// Package main demonstrates hybrid indexing: historical catch-up + live monitoring
// This shows production-ready blockchain indexing with both modes
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"indexer-go/internal/blockchain"
	"indexer-go/internal/config"
	"indexer-go/internal/database"
	"indexer-go/internal/indexer"

	"github.com/ethereum/go-ethereum/common"
)

func main() {
	fmt.Println("🔄 Phase 6: Hybrid Indexer - Historical + Live Processing")
	fmt.Println("========================================================")

	// Parse command line arguments
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run main.go <chain_name> [catch_up_blocks] [num_workers]")
		fmt.Println("")
		fmt.Println("Examples:")
		fmt.Println("  go run examples/test-hybrid-indexer/main.go ethereum")
		fmt.Println("  go run examples/test-hybrid-indexer/main.go polygon 100 6")
		fmt.Println("  go run examples/test-hybrid-indexer/main.go bsc 50 4")
		fmt.Println("")
		fmt.Println("This will:")
		fmt.Println("  1. Catch up on historical blocks")
		fmt.Println("  2. Start live event monitoring")
		fmt.Println("  3. Continue until Ctrl+C")
		os.Exit(1)
	}

	chainName := os.Args[1]

	// Default catch-up blocks
	catchUpBlocks := uint64(50)
	if len(os.Args) > 2 {
		blocks, err := strconv.ParseUint(os.Args[2], 10, 64)
		if err != nil {
			log.Fatalf("Invalid catch_up_blocks: %v", err)
		}
		catchUpBlocks = blocks
	}

	// Default workers
	numWorkers := 4
	if len(os.Args) > 3 {
		workers, err := strconv.Atoi(os.Args[3])
		if err != nil {
			log.Fatalf("Invalid num_workers: %v", err)
		}
		numWorkers = workers
	}

	fmt.Printf("🎯 Configuration: %s chain, %d catch-up blocks, %d workers\n",
		chainName, catchUpBlocks, numWorkers)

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

	// Get chain from database
	chain, err := dbClient.GetChainByName(ctx, chainName)
	if err != nil {
		log.Fatalf("Failed to get chain from database: %v", err)
	}

	// Get USDT contract address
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

	// Configure hybrid indexer
	hybridConfig := indexer.HybridConfig{
		NumWorkers:     numWorkers,
		RateLimit:      200 * time.Millisecond, // 5 requests/second
		BatchSize:      10,
		LiveMonitoring: true,
		CatchUpBlocks:  catchUpBlocks,
		StatsInterval:  30 * time.Second, // Report stats every 30 seconds
	}

	// Create hybrid indexer
	hybridIndexer := indexer.NewHybridIndexer(
		ethClient,
		dbClient,
		int(chain.ID),
		chainName,
		usdtAddress,
		hybridConfig,
	)

	// Setup graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Start the hybrid indexer
	fmt.Printf("\n🚀 Starting hybrid indexer at %s\n", time.Now().Format("15:04:05"))

	err = hybridIndexer.Start(ctx)
	if err != nil {
		log.Fatalf("Failed to start hybrid indexer: %v", err)
	}

	fmt.Println("\n✅ Hybrid indexer is now running!")
	fmt.Println("   - Historical catch-up completed")
	fmt.Println("   - Live monitoring active")
	fmt.Println("   - Press Ctrl+C to stop")

	// Wait for shutdown signal
	<-sigChan
	fmt.Println("\n🛑 Received shutdown signal...")

	// Graceful shutdown
	hybridIndexer.Stop()
	cancel()

	// Final statistics
	fmt.Println("\n📊 Final Statistics:")
	stats := hybridIndexer.GetStatistics(ctx)

	fmt.Printf("   Historical blocks processed: %d\n", stats.HistoricalBlocks)
	fmt.Printf("   Historical payments found: %d\n", stats.HistoricalPayments)
	fmt.Printf("   Historical errors: %d\n", stats.HistoricalErrors)
	fmt.Printf("   Last block processed: %d\n", stats.LastBlockProcessed)

	liveStatus := "❌ Offline"
	if stats.IsLive {
		liveStatus = "✅ Live"
	}
	fmt.Printf("   Live monitoring status: %s\n", liveStatus)

	fmt.Println("\n🎉 Hybrid indexer demo complete!")
	fmt.Printf("💡 Database state updated - next run will continue from block %d\n",
		stats.LastBlockProcessed+1)
}

/*
🎯 HYBRID INDEXER DEMO FEATURES:

1. **Intelligent Startup**:
   - Checks last processed block from database
   - Determines historical catch-up requirements
   - Seamlessly transitions to live monitoring

2. **Production Patterns**:
   - Graceful shutdown handling
   - Continuous statistics reporting
   - State persistence between runs

3. **Flexible Configuration**:
   - Configurable catch-up block count
   - Adjustable worker pool size
   - Chain-specific optimization

4. **Real-World Usage**:
   - Handles network interruptions
   - Resumes from last known state
   - Processes both historical and live data

USAGE SCENARIOS:

# Start fresh indexer for Ethereum
go run examples/test-hybrid-indexer/main.go ethereum

# Catch up 100 blocks on Polygon with 6 workers
go run examples/test-hybrid-indexer/main.go polygon 100 6

# Conservative setup for BSC
go run examples/test-hybrid-indexer/main.go bsc 50 4

PRODUCTION BENEFITS:
- Zero data loss (resumes from last processed block)
- High throughput (concurrent historical processing)
- Real-time updates (live event monitoring)
- Fault tolerance (graceful error handling)

This is production-ready blockchain indexing!
*/