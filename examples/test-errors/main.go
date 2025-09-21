// Package main demonstrates our enhanced error handling system
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"indexer-go/internal/client"
	"indexer-go/internal/config"
	"indexer-go/internal/errors"
)

func main() {
	fmt.Println("🧪 Testing Enhanced Error Handling")
	fmt.Println("==================================")

	// Test different error scenarios
	testValidChain()
	testInvalidChain()
	testNetworkErrors()
	testErrorAggregation()
}

func testValidChain() {
	fmt.Println("\n✅ Test 1: Valid Chain Connection")
	fmt.Println("--------------------------------")

	cfg := config.NewConfig()
	cfg.LoadFromEnv()

	// Test with a working chain
	chainConfig, err := cfg.GetChain("ethereum")
	if err != nil {
		log.Printf("Config error: %v", err)
		return
	}

	ethClient := client.NewEthereumClient(chainConfig)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	blockNumber, err := ethClient.GetLatestBlockNumber(ctx)
	if err != nil {
		// Our enhanced error handling in action
		if indexerErr, ok := err.(*errors.IndexerError); ok {
			fmt.Printf("❌ Structured error occurred:\n")
			fmt.Printf("  Code: %s\n", indexerErr.Code)
			fmt.Printf("  Message: %s\n", indexerErr.Message)
			fmt.Printf("  Timestamp: %s\n", indexerErr.Timestamp.Format(time.RFC3339))

			if len(indexerErr.Details) > 0 {
				fmt.Printf("  Details: %+v\n", indexerErr.Details)
			}

			if indexerErr.IsRetryable() {
				fmt.Printf("  → This error is retryable\n")
			} else {
				fmt.Printf("  → This error is not retryable\n")
			}
		} else {
			fmt.Printf("❌ Generic error: %v\n", err)
		}
		return
	}

	fmt.Printf("✅ Successfully got block number: %s\n", blockNumber)
}

func testInvalidChain() {
	fmt.Println("\n❌ Test 2: Invalid Chain Configuration")
	fmt.Println("-------------------------------------")

	cfg := config.NewConfig()
	cfg.LoadFromEnv()

	// Test with invalid chain
	_, err := cfg.GetChain("nonexistent")
	if err != nil {
		fmt.Printf("Expected config error: %v\n", err)
	}

	// Test with bad RPC URL
	badConfig := &config.ChainConfig{
		Name:        "TestChain",
		ChainID:     999,
		RPCURL:      "http://invalid-url-that-does-not-exist.com",
		USDTAddress: "0x123",
		Timeout:     5 * time.Second,
		MaxRetries:  2,
	}

	badClient := client.NewEthereumClient(badConfig)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	_, err = badClient.GetLatestBlockNumber(ctx)
	if indexerErr, ok := err.(*errors.IndexerError); ok {
		fmt.Printf("✅ Caught network error:\n")
		fmt.Printf("  Code: %s\n", indexerErr.Code)
		fmt.Printf("  Message: %s\n", indexerErr.Message)
		fmt.Printf("  Retryable: %t\n", indexerErr.IsRetryable())
	}
}

func testNetworkErrors() {
	fmt.Println("\n🌐 Test 3: Network Error Scenarios")
	fmt.Println("----------------------------------")

	// Test timeout scenario
	timeoutConfig := &config.ChainConfig{
		Name:        "TimeoutTest",
		ChainID:     1,
		RPCURL:      "https://httpstat.us/408", // Returns 408 Request Timeout
		USDTAddress: "0x123",
		Timeout:     2 * time.Second,
		MaxRetries:  2,
	}

	timeoutClient := client.NewEthereumClient(timeoutConfig)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	_, err := timeoutClient.GetLatestBlockNumber(ctx)
	if indexerErr, ok := err.(*errors.IndexerError); ok {
		fmt.Printf("✅ Caught timeout error:\n")
		fmt.Printf("  Code: %s\n", indexerErr.Code)
		fmt.Printf("  Retryable: %t\n", indexerErr.IsRetryable())
		if url, ok := indexerErr.Details["url"].(string); ok {
			fmt.Printf("  Failed URL: %s\n", url)
		}
	}

	// Test rate limiting scenario
	rateLimitConfig := &config.ChainConfig{
		Name:        "RateLimitTest",
		ChainID:     1,
		RPCURL:      "https://httpstat.us/429", // Returns 429 Too Many Requests
		USDTAddress: "0x123",
		Timeout:     2 * time.Second,
		MaxRetries:  1,
	}

	rateLimitClient := client.NewEthereumClient(rateLimitConfig)
	ctx2, cancel2 := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel2()

	_, err = rateLimitClient.GetLatestBlockNumber(ctx2)
	if indexerErr, ok := err.(*errors.IndexerError); ok {
		fmt.Printf("✅ Caught rate limit error:\n")
		fmt.Printf("  Code: %s\n", indexerErr.Code)
		fmt.Printf("  Retryable: %t\n", indexerErr.IsRetryable())
	}
}

func testErrorAggregation() {
	fmt.Println("\n📊 Test 4: Error Aggregation")
	fmt.Println("----------------------------")

	cfg := config.NewConfig()
	cfg.LoadFromEnv()

	errorGroup := errors.NewErrorGroup()
	chains := []string{"ethereum", "bsc", "polygon", "nonexistent"}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	// Try to get block numbers from multiple chains
	for _, chainName := range chains {
		chainConfig, err := cfg.GetChain(chainName)
		if err != nil {
			// Add config error to group
			configErr := errors.NewConfigError(
				errors.ErrCodeUnsupportedChain,
				fmt.Sprintf("Chain '%s' not supported", chainName),
				map[string]interface{}{"chain": chainName},
			)
			errorGroup.Add(configErr)
			continue
		}

		client := client.NewEthereumClient(chainConfig)
		blockNumber, err := client.GetLatestBlockNumber(ctx)
		if err != nil {
			errorGroup.Add(err)
		} else {
			fmt.Printf("✅ %s: block %s\n", chainName, blockNumber)
		}
	}

	if errorGroup.HasErrors() {
		fmt.Printf("\n❌ Aggregated errors occurred:\n")
		for i, err := range errorGroup.Errors() {
			if indexerErr, ok := err.(*errors.IndexerError); ok {
				fmt.Printf("  %d. [%s] %s\n", i+1, indexerErr.Code, indexerErr.Message)
			} else {
				fmt.Printf("  %d. %v\n", i+1, err)
			}
		}

		// Check for retryable errors
		if retryableErr := errorGroup.GetFirstRetryable(); retryableErr != nil {
			fmt.Printf("\n🔄 Found retryable error: %v\n", retryableErr)
		}
	}
}

/*
🎯 WHAT THIS TEST DEMONSTRATES:

1. **STRUCTURED ERROR INFORMATION**:
   • Error codes for programmatic handling
   • Rich context in error details
   • Timestamps for debugging
   • Retryable vs non-retryable classification

2. **ERROR CATEGORIZATION**:
   • Network errors (connection, timeout, rate limiting)
   • Configuration errors (invalid chains)
   • Blockchain errors (parsing, validation)

3. **RETRY LOGIC**:
   • Automatic retries for temporary failures
   • Exponential backoff
   • Context cancellation support

4. **ERROR AGGREGATION**:
   • Collecting multiple errors from batch operations
   • Finding retryable errors in groups
   • Clean error reporting

5. **PRODUCTION READINESS**:
   • Proper error classification for monitoring
   • Actionable error information
   • Consistent error handling across components

This is the foundation that will support:
- Phase 3: Concurrent error handling
- Phase 4: Database error integration
- Phase 5: Real-time error monitoring
- Phase 6: Multi-chain error coordination
- Phase 7: API error responses
*/