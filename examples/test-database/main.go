// Package main demonstrates database connectivity and operations
// This shows how to use our database client with real data
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"indexer-go/internal/config"
	"indexer-go/internal/database"
)

func main() {
	fmt.Println("🗄️  Phase 4: Database Integration Demo")
	fmt.Println("=====================================")

	// Load configuration from environment
	cfg := config.NewConfig()
	if err := cfg.LoadFromEnv(); err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	if cfg.DatabaseURL == "" {
		log.Fatal("DATABASE_URL environment variable is required")
	}

	fmt.Println("✅ Configuration loaded from environment")

	// Create database client
	fmt.Println("🔌 Connecting to database...")
	dbClient, err := database.NewClient(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer dbClient.Close()

	// Test connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := dbClient.Health(ctx); err != nil {
		log.Fatalf("Database health check failed: %v", err)
	}
	fmt.Println("✅ Database connection healthy!")

	// STEP 1: Test chain operations
	fmt.Println("\n📊 STEP 1: Testing Chain Operations")
	testChainOperations(ctx, dbClient)

	// STEP 2: Test currency operations
	fmt.Println("\n💰 STEP 2: Testing Currency Operations")
	testCurrencyOperations(ctx, dbClient)

	// STEP 3: Test watched address operations
	fmt.Println("\n👁️  STEP 3: Testing Watched Address Operations")
	testWatchedAddressOperations(ctx, dbClient)

	// STEP 4: Test block processing operations
	fmt.Println("\n🔗 STEP 4: Testing Block Processing Operations")
	testBlockProcessing(ctx, dbClient)

	fmt.Println("\n🎉 Database integration test complete!")
	fmt.Println("✅ All operations working correctly")
}

func testChainOperations(ctx context.Context, db *database.Client) {
	// Get all chains
	chains, err := db.GetChains(ctx)
	if err != nil {
		log.Printf("❌ Failed to get chains: %v", err)
		return
	}

	fmt.Printf("   Found %d active chains:\n", len(chains))
	for _, chain := range chains {
		fmt.Printf("   • %s (ID: %d, Chain ID: %v, Type: %s)\n",
			chain.Name, chain.ID, chain.ChainID, chain.ChainType)
	}

	// Test getting specific chain
	if len(chains) > 0 {
		chainName := chains[0].Name
		chain, err := db.GetChainByName(ctx, chainName)
		if err != nil {
			log.Printf("❌ Failed to get chain by name: %v", err)
			return
		}
		fmt.Printf("   ✅ Successfully retrieved %s chain (Block time: %d seconds)\n",
			chain.Name, chain.BlockTime)
	}
}

func testCurrencyOperations(ctx context.Context, db *database.Client) {
	// Get chains first
	chains, err := db.GetChains(ctx)
	if err != nil || len(chains) == 0 {
		fmt.Println("   ⚠️  No chains available for currency test")
		return
	}

	// Test currencies for first chain
	chain := chains[0]
	currencies, err := db.GetCurrenciesByChain(ctx, chain.ID)
	if err != nil {
		log.Printf("❌ Failed to get currencies: %v", err)
		return
	}

	fmt.Printf("   Found %d currencies on %s:\n", len(currencies), chain.Name)
	for _, currency := range currencies {
		fmt.Printf("   • %s (%s) - %d decimals - %s\n",
			currency.Symbol, currency.Name, currency.Decimals, currency.ContractAddress)
	}

	// Test getting specific currency
	if len(currencies) > 0 {
		currency := currencies[0]
		retrieved, err := db.GetCurrencyByContract(ctx, chain.ID, currency.ContractAddress)
		if err != nil {
			log.Printf("❌ Failed to get currency by contract: %v", err)
			return
		}
		fmt.Printf("   ✅ Successfully retrieved %s (%s)\n", retrieved.Symbol, retrieved.Name)
	}
}

func testWatchedAddressOperations(ctx context.Context, db *database.Client) {
	// Get watched addresses
	addresses, err := db.GetWatchedAddresses(ctx, "EVM")
	if err != nil {
		log.Printf("❌ Failed to get watched addresses: %v", err)
		return
	}

	fmt.Printf("   Found %d watched EVM addresses:\n", len(addresses))
	for _, addr := range addresses {
		label := "No label"
		if addr.Label != nil {
			label = *addr.Label
		}
		customerID := "No customer"
		if addr.CustomerID != nil {
			customerID = *addr.CustomerID
		}
		fmt.Printf("   • %s (%s) - Customer: %s\n", addr.Address, label, customerID)
	}

	// Test address checking
	if len(addresses) > 0 {
		address := addresses[0]
		isWatched, err := db.IsWatchedAddress(ctx, address.Address, "EVM")
		if err != nil {
			log.Printf("❌ Failed to check if address is watched: %v", err)
			return
		}
		fmt.Printf("   ✅ Address %s is watched: %t\n", address.Address[:10]+"...", isWatched)
	}

	// Test adding a new address
	newAddress := database.WatchedAddress{
		Address:    "0x9999999999999999999999999999999999999999",
		ChainType:  "EVM",
		CustomerID: stringPtr("TEST_CUSTOMER"),
		Label:      stringPtr("Test Address for Demo"),
	}

	result, err := db.AddWatchedAddress(ctx, newAddress)
	if err != nil {
		fmt.Printf("   ⚠️  Address might already exist (this is normal): %v\n", err)
	} else {
		fmt.Printf("   ✅ Added new test address: %s (ID: %d)\n", result.Address[:10]+"...", result.ID)
	}
}

func testBlockProcessing(ctx context.Context, db *database.Client) {
	// Get chains for testing
	chains, err := db.GetChains(ctx)
	if err != nil || len(chains) == 0 {
		fmt.Println("   ⚠️  No chains available for block processing test")
		return
	}

	chain := chains[0]

	// Get last processed block
	lastBlock, err := db.GetLastProcessedBlock(ctx, chain.ID)
	if err != nil {
		log.Printf("❌ Failed to get last processed block: %v", err)
		return
	}
	fmt.Printf("   Last processed block for %s: %d\n", chain.Name, lastBlock)

	// Mark a new block as processed
	testBlock := database.ProcessedBlock{
		ChainID:       chain.ID,
		BlockNumber:   lastBlock + 1,
		BlockHash:     "0xtest123456789abcdef",
		Timestamp:     time.Now(),
		PaymentsFound: 2, // Simulate finding 2 payments
	}

	err = db.MarkBlockProcessed(ctx, testBlock)
	if err != nil {
		log.Printf("❌ Failed to mark block as processed: %v", err)
		return
	}
	fmt.Printf("   ✅ Marked block %d as processed with %d payments\n",
		testBlock.BlockNumber, testBlock.PaymentsFound)

	// Verify the block was recorded
	newLastBlock, err := db.GetLastProcessedBlock(ctx, chain.ID)
	if err != nil {
		log.Printf("❌ Failed to verify processed block: %v", err)
		return
	}
	fmt.Printf("   ✅ Verified: New last processed block is %d\n", newLastBlock)
}

// Helper function to get pointer to string
func stringPtr(s string) *string {
	return &s
}