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

	// STEP 3: Real blockchain fetching comparison
	fmt.Println("\n" + strings.Repeat("=", 60))
	fmt.Println("REAL BLOCKCHAIN PERFORMANCE TEST - CHANNELS vs SEQUENTIAL")
	fmt.Println(strings.Repeat("=", 60))

	// Test with a small range of blocks
	fromBlock := uint64(19500000) // Recent Ethereum block
	toBlock := fromBlock + 4      // 5 blocks total

	// Sequential fetching
	fmt.Println("\n📊 ROUND 1: Sequential Fetching")
	sequentialBlocks, err := concurrentFetcher.FetchBlocksSequential(ctx, fromBlock, toBlock)
	if err != nil {
		fmt.Printf("Sequential fetch error: %v\n", err)
	} else {
		fmt.Printf("Sequential result: %d blocks fetched\n", len(sequentialBlocks))
	}

	// Concurrent fetching with channels
	fmt.Println("\n📊 ROUND 2: Concurrent Fetching with Channels")
	concurrentBlocks, err := concurrentFetcher.FetchBlocksConcurrentWithChannels(ctx, fromBlock, toBlock)
	if err != nil {
		fmt.Printf("Concurrent fetch error: %v\n", err)
	} else {
		fmt.Printf("Concurrent result: %d blocks fetched\n", len(concurrentBlocks))
	}

	fmt.Println("\n" + strings.Repeat("-", 40))
	fmt.Println("🎯 PERFORMANCE COMPARISON COMPLETE!")
	fmt.Println("Notice how channels coordinate the work between workers!")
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