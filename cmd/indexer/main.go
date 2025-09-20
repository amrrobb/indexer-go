// Package main for the indexer application
// This demonstrates how to structure a Go application with proper architecture
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"indexer-go/internal/client"
	"indexer-go/internal/config"
)

func main() {
	fmt.Println("🚀 EVM USDT Indexer - Phase 2: Proper Architecture")
	fmt.Println("==================================================")

	// Step 1: Load configuration
	cfg := config.NewConfig()
	err := cfg.LoadFromEnv()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Step 2: Validate configuration
	err = cfg.Validate()
	if err != nil {
		log.Fatalf("Invalid configuration: %v", err)
	}

	fmt.Printf("✅ Configuration loaded successfully\n")
	fmt.Printf("📋 Server: %s:%d\n", cfg.Host, cfg.Port)
	fmt.Printf("📋 Log Level: %s\n", cfg.LogLevel)
	fmt.Printf("📋 Debug Mode: %t\n", cfg.Debug)

	// Step 3: List available chains
	chains := cfg.ListChains()
	fmt.Printf("📋 Available chains: %v\n", chains)

	// Step 4: Test each blockchain client
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	for _, chainName := range chains {
		fmt.Printf("\n🔗 Testing %s chain...\n", chainName)
		err := testChain(ctx, cfg, chainName)
		if err != nil {
			fmt.Printf("❌ %s failed: %v\n", chainName, err)
		} else {
			fmt.Printf("✅ %s connection successful!\n", chainName)
		}
	}

	fmt.Println("\n🎉 Phase 2 Complete! All chains tested.")
}

// testChain tests connection to a specific blockchain
// This demonstrates using interfaces and dependency injection
func testChain(ctx context.Context, cfg *config.Config, chainName string) error {
	// Get chain configuration
	chainConfig, err := cfg.GetChain(chainName)
	if err != nil {
		return fmt.Errorf("failed to get chain config: %w", err)
	}

	// Create client - this could be any implementation of BlockchainClient
	var blockchainClient client.BlockchainClient
	blockchainClient = client.NewEthereumClient(chainConfig)

	// Test health check
	if !blockchainClient.IsHealthy(ctx) {
		return fmt.Errorf("health check failed")
	}

	// Get latest block number
	blockNumber, err := blockchainClient.GetLatestBlockNumber(ctx)
	if err != nil {
		return fmt.Errorf("failed to get latest block: %w", err)
	}

	// Get chain ID to verify we're connected to the right network
	chainID, err := blockchainClient.GetChainID(ctx)
	if err != nil {
		return fmt.Errorf("failed to get chain ID: %w", err)
	}

	// Display results
	fmt.Printf("  📦 Latest Block: %s\n", blockNumber)
	fmt.Printf("  🆔 Chain ID: %s\n", chainID)
	fmt.Printf("  🏠 USDT Address: %s\n", chainConfig.USDTAddress)
	fmt.Printf("  🌐 RPC URL: %s\n", chainConfig.RPCURL)

	// Test getting block details (just latest block, no full transactions)
	blockDetails, err := blockchainClient.GetBlockByNumber(ctx, blockNumber, false)
	if err != nil {
		return fmt.Errorf("failed to get block details: %w", err)
	}

	// Just verify we got some data back
	if blockDetails == nil {
		return fmt.Errorf("received nil block details")
	}

	fmt.Printf("  ✅ Block details retrieved successfully\n")

	return nil
}

/*
🔍 KEY CONCEPTS DEMONSTRATED:

1. **Clean Architecture**:
   - cmd/indexer/main.go - application entry point
   - internal/config - configuration management
   - internal/client - blockchain client implementations

2. **Dependency Injection**:
   - testChain() accepts interfaces, not concrete types
   - Easy to swap implementations or add new blockchain types

3. **Interface Usage**:
   - var blockchainClient client.BlockchainClient
   - Works with any type that implements BlockchainClient interface

4. **Configuration Pattern**:
   - Load → Validate → Use
   - Environment variable support with defaults

5. **Context Usage**:
   - context.WithTimeout() for operation timeouts
   - Passing context through call chain

6. **Error Handling**:
   - Check errors at every step
   - Wrap errors with context using fmt.Errorf("msg: %w", err)

7. **Resource Management**:
   - defer cancel() ensures context cleanup

8. **Real Multi-chain Support**:
   - Same interface works with Ethereum, BSC, Polygon, Arbitrum
   - Easy to add new chains by implementing BlockchainClient

This structure is production-ready and follows Go best practices!
*/