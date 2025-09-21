// Package main demonstrates concurrent block fetching with goroutines
package main

import (
	"context"
	"fmt"
	"strings"
	"time"

	"indexer-go/internal/client"
	"indexer-go/internal/config"
)

func main() {
	fmt.Println("🚀 Phase 3: Goroutines & Concurrency Demo")
	fmt.Println("==========================================")

	// Set up our blockchain client (using what we built in Phase 2)
	cfg := config.NewConfig()
	cfg.LoadFromEnv()

	// Get Ethereum configuration
	chainConfig, err := cfg.GetChain("ethereum")
	if err != nil {
		fmt.Printf("Config error: %v\n", err)
		return
	}

	// Create our blockchain client and concurrent fetcher
	ethClient := client.NewEthereumClient(chainConfig)
	concurrentFetcher := client.NewConcurrentBlockFetcher(ethClient, "ethereum", 5)

	// Create context with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// STEP 1: Demo basic goroutines concepts
	concurrentFetcher.DemoGoroutinesBasics(ctx)

	// STEP 2: Demo channels concepts
	concurrentFetcher.DemoChannelsBasics()

	// STEP 3: Complete performance comparison
	fmt.Println("\n" + strings.Repeat("=", 80))
	fmt.Println("COMPLETE PERFORMANCE TEST - SEQUENTIAL vs BASIC CONCURRENT vs ADVANCED POOL")
	fmt.Println(strings.Repeat("=", 80))

	// Test with a small range of blocks
	fromBlock := uint64(19500000) // Recent Ethereum block
	toBlock := fromBlock + 4      // 5 blocks total

	// ROUND 1: Sequential fetching
	fmt.Println("\n📊 ROUND 1: Sequential Fetching (Baseline)")
	fmt.Println(strings.Repeat("-", 50))
	sequentialBlocks, err := concurrentFetcher.FetchBlocksSequential(ctx, fromBlock, toBlock)
	if err != nil {
		fmt.Printf("Sequential fetch error: %v\n", err)
	} else {
		fmt.Printf("Sequential result: %d blocks fetched\n", len(sequentialBlocks))
	}

	// ROUND 2: Basic concurrent fetching with channels
	fmt.Println("\n📊 ROUND 2: Basic Concurrent Fetching with Channels")
	fmt.Println(strings.Repeat("-", 50))
	concurrentBlocks, err := concurrentFetcher.FetchBlocksConcurrentWithChannels(ctx, fromBlock, toBlock)
	if err != nil {
		fmt.Printf("Concurrent fetch error: %v\n", err)
	} else {
		fmt.Printf("Concurrent result: %d blocks fetched\n", len(concurrentBlocks))
	}

	// ROUND 3: Production-ready advanced pool
	fmt.Println("\n📊 ROUND 3: Production-Ready Advanced Worker Pool")
	fmt.Println(strings.Repeat("-", 50))
	advancedBlocks, err := concurrentFetcher.FetchBlocksWithAdvancedPool(ctx, fromBlock, toBlock)
	if err != nil {
		fmt.Printf("Advanced pool fetch error: %v\n", err)
	} else {
		fmt.Printf("Advanced pool result: %d blocks fetched\n", len(advancedBlocks))
	}

	// PERFORMANCE SUMMARY
	fmt.Println("\n" + strings.Repeat("=", 60))
	fmt.Println("🎯 PHASE 3 COMPLETE - CONCURRENCY MASTERED!")
	fmt.Println(strings.Repeat("=", 60))
	fmt.Println("\n🏆 What you've learned:")
	fmt.Println("  ✅ Goroutines - lightweight concurrency primitives")
	fmt.Println("  ✅ Channels - safe communication between goroutines")
	fmt.Println("  ✅ Worker Pools - scalable concurrent processing")
	fmt.Println("  ✅ Rate Limiting - preventing API overwhelming")
	fmt.Println("  ✅ Context Cancellation - graceful shutdown")
	fmt.Println("  ✅ Circuit Breakers - failure protection")
	fmt.Println("  ✅ Retry Logic - resilient error handling")
	fmt.Println("  ✅ Performance Monitoring - production metrics")

	fmt.Println("\n🚀 Ready for Phase 4: Database Integration & USDT Parsing!")
}

/*
🎯 WHAT YOU'LL SEE WHEN RUNNING THIS:

1. **GOROUTINES DEMO**:
   • Sequential: Takes ~1.5 seconds (3 blocks × 500ms each)
   • Concurrent: Takes ~500ms (all 3 blocks in parallel)
   • Lifecycle: Shows how goroutines start/finish independently

2. **REAL BLOCKCHAIN FETCHING**:
   • Actual HTTP requests to Ethereum
   • Your professional error handling in action
   • Performance baseline for comparison

3. **KEY OBSERVATIONS**:
   • Goroutines are lightweight - no performance overhead
   • Real network requests show dramatic speed improvement
   • Error handling works seamlessly with concurrency
   • Context cancellation prevents hanging requests

NEXT STEP: We'll add channels for safe communication between goroutines!
*/