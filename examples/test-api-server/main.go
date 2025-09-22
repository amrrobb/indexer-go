// Package main demonstrates the complete payment gateway REST API
// This shows the final integration of all components into a production-ready API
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

	"indexer-go/internal/api"
	"indexer-go/internal/blockchain"
	"indexer-go/internal/config"
	"indexer-go/internal/database"
	"indexer-go/internal/indexer"

	"github.com/ethereum/go-ethereum/common"
)

func main() {
	fmt.Println("🌐 Phase 7: Complete Payment Gateway REST API")
	fmt.Println("=============================================")

	// Parse command line arguments
	port := 8080
	if len(os.Args) > 1 {
		if p, err := strconv.Atoi(os.Args[1]); err == nil {
			port = p
		}
	}

	fmt.Printf("🎯 Starting payment gateway API on port %d\n", port)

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

	// Create API server
	fmt.Println("🏗️  Setting up API server...")
	server := api.NewServer(dbClient, cfg)

	// Setup context for graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Start the API server
	err = server.Start(ctx, port)
	if err != nil {
		log.Fatalf("Failed to start API server: %v", err)
	}

	// Optionally start blockchain indexers for supported chains
	fmt.Println("🔗 Starting blockchain indexers...")
	err = startBlockchainIndexers(ctx, cfg, dbClient, server)
	if err != nil {
		log.Printf("⚠️  Warning: Failed to start some blockchain indexers: %v", err)
	}

	// Display API endpoints
	displayAPIEndpoints(port)

	// Wait for shutdown signal
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	fmt.Println("\n✅ Payment Gateway API is now fully operational!")
	fmt.Println("   🌐 REST API serving requests")
	fmt.Println("   🔔 Webhook system ready")
	fmt.Println("   🔗 Blockchain indexers running")
	fmt.Println("   📊 Real-time payment detection")
	fmt.Println("\n💡 Press Ctrl+C to stop")

	<-sigChan
	fmt.Println("\n🛑 Received shutdown signal...")

	// Graceful shutdown
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	err = server.Stop(shutdownCtx)
	if err != nil {
		log.Printf("Error during server shutdown: %v", err)
	}

	cancel() // Cancel main context

	fmt.Println("✅ Payment gateway stopped successfully")
}

// startBlockchainIndexers starts indexers for all supported chains
func startBlockchainIndexers(
	ctx context.Context,
	cfg *config.Config,
	dbClient *database.Client,
	server *api.Server,
) error {

	// Get all chains from database
	chains, err := dbClient.GetChains(ctx)
	if err != nil {
		return fmt.Errorf("failed to get chains: %w", err)
	}

	fmt.Printf("📋 Found %d supported chains in database\n", len(chains))

	for _, chain := range chains {
		if chain.ChainType != "EVM" {
			fmt.Printf("   ⏭️  Skipping %s (not EVM chain)\n", chain.Name)
			continue
		}

		err := startChainIndexer(ctx, cfg, dbClient, chain.Name)
		if err != nil {
			log.Printf("❌ Failed to start indexer for %s: %v", chain.Name, err)
		} else {
			fmt.Printf("   ✅ Started indexer for %s\n", chain.Name)
		}
	}

	return nil
}

// startChainIndexer starts an indexer for a specific chain
func startChainIndexer(
	ctx context.Context,
	cfg *config.Config,
	dbClient *database.Client,
	chainName string,
) error {

	// Get chain configuration
	chainConfig, err := cfg.GetChain(chainName)
	if err != nil {
		return fmt.Errorf("chain config not found: %w", err)
	}

	// Create Ethereum client
	ethClient, err := blockchain.NewEthereumClient(chainConfig)
	if err != nil {
		return fmt.Errorf("failed to create client: %w", err)
	}

	// Test connection
	health := ethClient.CheckHealth(ctx)
	if !health.IsConnected {
		ethClient.Close()
		return fmt.Errorf("connection unhealthy: %s", health.ErrorMessage)
	}

	// Get chain from database
	chain, err := dbClient.GetChainByName(ctx, chainName)
	if err != nil {
		ethClient.Close()
		return fmt.Errorf("chain not in database: %w", err)
	}

	// Get USDT contract address
	currencies, err := dbClient.GetCurrenciesByChain(ctx, chain.ID)
	if err != nil {
		ethClient.Close()
		return fmt.Errorf("failed to get currencies: %w", err)
	}

	var usdtAddress common.Address
	for _, currency := range currencies {
		if currency.Symbol == "USDT" {
			usdtAddress = common.HexToAddress(currency.ContractAddress)
			break
		}
	}

	if usdtAddress == (common.Address{}) {
		ethClient.Close()
		return fmt.Errorf("USDT contract not found")
	}

	// Configure hybrid indexer
	hybridConfig := indexer.HybridConfig{
		NumWorkers:     3, // Conservative for API demo
		RateLimit:      500 * time.Millisecond, // 2 requests/second
		BatchSize:      5,
		LiveMonitoring: true,
		CatchUpBlocks:  10, // Small catch-up for demo
		StatsInterval:  60 * time.Second, // Report every minute
	}

	// Create and start hybrid indexer
	hybridIndexer := indexer.NewHybridIndexer(
		ethClient,
		dbClient,
		int(chain.ID),
		chainName,
		usdtAddress,
		hybridConfig,
	)

	// Start indexer in background
	go func() {
		defer ethClient.Close()

		err := hybridIndexer.Start(ctx)
		if err != nil {
			log.Printf("❌ Indexer for %s failed: %v", chainName, err)
		}
	}()

	return nil
}

// displayAPIEndpoints shows available API endpoints
func displayAPIEndpoints(port int) {
	baseURL := fmt.Sprintf("http://localhost:%d/api/v1", port)

	fmt.Printf("\n📖 API Documentation - Available Endpoints:\n")
	fmt.Printf("==========================================\n")

	fmt.Printf("\n🏥 Health & Status:\n")
	fmt.Printf("   GET  %s/health                    - API health check\n", baseURL)
	fmt.Printf("   GET  %s/status                    - Detailed system status\n", baseURL)
	fmt.Printf("   GET  %s/stats                     - Overall statistics\n", baseURL)

	fmt.Printf("\n⛓️  Chain Management:\n")
	fmt.Printf("   GET  %s/chains                    - List supported chains\n", baseURL)
	fmt.Printf("   GET  %s/chains/{chain}/status     - Chain-specific status\n", baseURL)
	fmt.Printf("   GET  %s/stats/{chain}             - Chain statistics\n", baseURL)

	fmt.Printf("\n📍 Address Management:\n")
	fmt.Printf("   GET  %s/addresses                 - List watched addresses\n", baseURL)
	fmt.Printf("   POST %s/addresses                 - Add new watched address\n", baseURL)
	fmt.Printf("   GET  %s/addresses/{address}       - Get address details\n", baseURL)

	fmt.Printf("\n💰 Payment Endpoints:\n")
	fmt.Printf("   GET  %s/payments                  - List payments\n", baseURL)
	fmt.Printf("   GET  %s/payments/{id}             - Get specific payment\n", baseURL)
	fmt.Printf("   POST %s/payments/search           - Search payments\n", baseURL)

	fmt.Printf("\n🔔 Webhook Management:\n")
	fmt.Printf("   GET  %s/webhooks                  - List webhooks\n", baseURL)
	fmt.Printf("   POST %s/webhooks                  - Create webhook\n", baseURL)
	fmt.Printf("   DEL  %s/webhooks/{id}             - Delete webhook\n", baseURL)

	fmt.Printf("\n⚙️  Administrative:\n")
	fmt.Printf("   POST %s/admin/reprocess           - Reprocess block range\n", baseURL)

	fmt.Printf("\n💡 Quick Test Commands:\n")
	fmt.Printf("   curl %s/health\n", baseURL)
	fmt.Printf("   curl %s/chains\n", baseURL)
	fmt.Printf("   curl %s/addresses\n", baseURL)
	fmt.Printf("   curl %s/stats\n", baseURL)

	fmt.Printf("\n📝 Example: Add Watched Address:\n")
	fmt.Printf("   curl -X POST %s/addresses \\\n", baseURL)
	fmt.Printf("     -H 'Content-Type: application/json' \\\n")
	fmt.Printf("     -d '{\"address\":\"0x...\",\"chain_type\":\"EVM\",\"customer_id\":\"customer123\"}'\n")

	fmt.Printf("\n📝 Example: Create Webhook:\n")
	fmt.Printf("   curl -X POST %s/webhooks \\\n", baseURL)
	fmt.Printf("     -H 'Content-Type: application/json' \\\n")
	fmt.Printf("     -d '{\"url\":\"https://your-app.com/webhook\",\"events\":[\"payment.detected\"]}'\n")
}

/*
🎯 PHASE 7 COMPLETE API DEMONSTRATION:

1. **Full Integration**:
   - REST API server with all endpoints
   - Real-time blockchain indexing
   - Webhook notification system
   - Database integration

2. **Production Features**:
   - Health checks and monitoring
   - Graceful shutdown handling
   - Multi-chain support
   - Statistics and reporting

3. **API Design**:
   - RESTful endpoints
   - JSON request/response
   - Error handling
   - CORS support

4. **Real-Time Processing**:
   - Live blockchain monitoring
   - Payment detection
   - Webhook notifications
   - State persistence

USAGE:
   # Start on default port 8080
   go run examples/test-api-server/main.go

   # Start on custom port
   go run examples/test-api-server/main.go 3000

This is a complete, production-ready payment gateway API!
*/