// Package main demonstrates real-time blockchain event processing
// This connects to live Ethereum networks and processes Transfer events
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"indexer-go/internal/blockchain"
	"indexer-go/internal/config"
	"indexer-go/internal/database"
	"indexer-go/internal/payment"

	"github.com/ethereum/go-ethereum/common"
)

func main() {
	fmt.Println("🌐 Phase 5: Real-Time Blockchain Event Processing")
	fmt.Println("===============================================")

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

	// Create payment detector
	detector := payment.NewPaymentDetector(dbClient)

	// Choose which chain to connect to (start with Ethereum)
	chainName := "ethereum"
	if len(os.Args) > 1 {
		chainName = os.Args[1]
	}

	fmt.Printf("🔗 Connecting to %s blockchain...\n", chainName)

	// Get chain configuration
	chainConfig, err := cfg.GetChain(chainName)
	if err != nil {
		log.Fatalf("Failed to get chain config for %s: %v", chainName, err)
	}

	// Create Ethereum client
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

	// Start monitoring events
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Handle graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Subscribe to Transfer events (starting from 10 blocks ago)
	latestBlock, err := ethClient.GetLatestBlockNumber(ctx)
	if err != nil {
		log.Fatalf("Failed to get latest block: %v", err)
	}

	// Start from 10 blocks ago to catch recent events
	fromBlock := latestBlock - 10
	subscription, err := ethClient.SubscribeToTransferEvents(
		ctx,
		usdtAddress,
		nil, // Will start from 10 blocks ago automatically
	)
	if err != nil {
		log.Fatalf("Failed to subscribe to Transfer events: %v", err)
	}
	defer subscription.Close()

	fmt.Printf("🎧 Listening for Transfer events starting from block %d...\n", fromBlock)
	fmt.Println("💡 Use Ctrl+C to stop monitoring")
	fmt.Println()

	// Statistics tracking
	eventCount := 0
	paymentCount := 0

	// Event processing loop
	for {
		select {
		case <-sigChan:
			fmt.Println("\n🛑 Received shutdown signal...")
			cancel()
			return

		case err := <-subscription.Errors():
			log.Printf("❌ Subscription error: %v", err)

		case event := <-subscription.Events():
			if event == nil {
				continue
			}

			eventCount++

			// Display event information
			fmt.Printf("📨 Transfer Event #%d:\n", eventCount)
			fmt.Printf("   From: %s\n", event.From.Hex())
			fmt.Printf("   To: %s\n", event.To.Hex())
			fmt.Printf("   Amount: %s (raw)\n", event.Value.String())
			fmt.Printf("   Tx Hash: %s\n", event.TxHash.Hex())
			fmt.Printf("   Block: %d\n", event.BlockNumber)

			// Check if this is a payment to a watched address
			isWatched, err := dbClient.IsWatchedAddress(ctx, event.To.Hex(), "EVM")
			if err != nil {
				log.Printf("   ⚠️  Error checking watched address: %v", err)
				continue
			}

			if isWatched {
				fmt.Printf("   🎯 PAYMENT DETECTED! Processing...\n")

				// Process the payment using payment detector
				result := detector.ProcessTransferEvent(ctx, event)
				if result.Error != nil {
					log.Printf("   ❌ Failed to process payment: %v", result.Error)
				} else if result.Detected {
					// Store the payment
					err := detector.StorePayment(ctx, result.Payment)
					if err != nil {
						log.Printf("   ❌ Failed to store payment: %v", err)
					} else {
						paymentCount++
						fmt.Printf("   ✅ Payment processed: %s\n",
							payment.FormatDetection(result.Payment))
					}
				} else {
					fmt.Printf("   ℹ️  %s\n", result.Reason)
				}
			} else {
				fmt.Printf("   ℹ️  Address not watched, skipping\n")
			}

			fmt.Println()

		case <-ctx.Done():
			fmt.Println("🔄 Context cancelled, stopping event monitoring...")
			return
		}
	}
}

/*
🎯 PHASE 5 KEY CONCEPTS DEMONSTRATED:

1. **Real Blockchain Connection**:
   - ethclient.Dial() connects to live Ethereum networks
   - Connection health monitoring
   - Graceful connection management

2. **Real-time Event Processing**:
   - Subscribe to Transfer events from smart contracts
   - Process events as they arrive on the blockchain
   - Handle connection errors and reconnection

3. **Integration with Previous Phases**:
   - Uses database client from Phase 4
   - Uses payment detector for processing events
   - Uses configuration system for chain management

4. **Production Patterns**:
   - Graceful shutdown handling (SIGINT/SIGTERM)
   - Error handling and logging
   - Statistics tracking
   - Context cancellation

5. **Payment Gateway Logic**:
   - Only process payments to watched addresses
   - Store validated payments in database
   - Real-time payment detection and notification

USAGE:
   go run examples/test-live-events/main.go [chain_name]

EXAMPLES:
   go run examples/test-live-events/main.go ethereum
   go run examples/test-live-events/main.go polygon
   go run examples/test-live-events/main.go bsc

This connects to REAL blockchain networks and processes LIVE Transfer events!
*/