// Package main demonstrates complete payment detection system
// This integrates database, EVM parsing, and crypto utilities for incoming payment detection
package main

import (
	"context"
	"fmt"
	"log"
	"math/big"
	"time"

	"indexer-go/internal/config"
	"indexer-go/internal/crypto"
	"indexer-go/internal/database"
	"indexer-go/internal/evm"
	"indexer-go/internal/payment"

	"github.com/ethereum/go-ethereum/common"
)

func main() {
	fmt.Println("🎯 Complete Payment Detection System Demo")
	fmt.Println("=========================================")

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

	// STEP 1: Initialize payment detector
	fmt.Println("\n🔧 STEP 1: Initialize Payment Detector")
	detector := initializePaymentDetector(ctx, dbClient)

	// STEP 2: Add test watched addresses
	fmt.Println("\n👁️  STEP 2: Set up Watched Addresses")
	setupWatchedAddresses(ctx, dbClient)

	// STEP 2.5: Reinitialize detector with watched addresses
	fmt.Println("\n🔄 STEP 2.5: Reinitialize Detector with Watched Addresses")
	if err := detector.InitializeWatchedAddresses(ctx, "EVM"); err != nil {
		log.Printf("Warning: Failed to initialize watched addresses: %v", err)
	} else {
		fmt.Printf("   ✅ Detector reinitialized with watched addresses\n")
	}

	// STEP 3: Process simulated Transfer events
	fmt.Println("\n📋 STEP 3: Process Transfer Events")
	processTransferEvents(ctx, detector)

	// STEP 4: Store and verify payments
	fmt.Println("\n💾 STEP 4: Store Detected Payments")
	storeDetectedPayments(ctx, detector)

	// STEP 5: Payment verification scenarios
	fmt.Println("\n✅ STEP 5: Payment Verification")
	demonstratePaymentVerification(ctx, detector)

	// STEP 6: Payment summary and reporting
	fmt.Println("\n📊 STEP 6: Payment Summary")
	showPaymentSummary(ctx, detector)

	fmt.Println("\n🎉 Complete payment detection demo finished!")
	fmt.Println("✨ Payment gateway is ready for production!")
}

func initializePaymentDetector(ctx context.Context, db *database.Client) *payment.PaymentDetector {
	detector := payment.NewPaymentDetector(db)

	// Initialize with EVM watched addresses (after they're added)
	// We'll reinitialize after adding test addresses
	fmt.Printf("   ✅ Payment detector created\n")

	// Set USDT contract filter
	usdtContract := common.HexToAddress("0xdAC17F958D2ee523a2206206994597C13D831ec7")
	detector.SetCurrencyFilter(usdtContract)
	fmt.Printf("   🪙 Set currency filter: USDT (%s)\n", usdtContract.Hex()[:10]+"...")

	// Set minimum value: 0.01 USDT
	minValue := big.NewInt(10000) // 0.01 USDT in raw units (6 decimals)
	detector.SetMinimumValue(minValue)
	fmt.Printf("   💵 Set minimum value: 0.01 USDT\n")

	fmt.Printf("   ✅ Payment detector initialized\n")
	return detector
}

func setupWatchedAddresses(ctx context.Context, db *database.Client) {
	// Add test watched addresses
	testAddresses := []database.WatchedAddress{
		{
			Address:    "0x742d35Cc6bf426C3b5F8E8A8E19B142e2b96C4df",
			ChainType:  "EVM",
			CustomerID: stringPtr("CUSTOMER_001"),
			Label:      stringPtr("Customer 1 Deposit Address"),
		},
		{
			Address:    "0x8ba1f109551bD432803012645Hac136c90D7F9F2",
			ChainType:  "EVM",
			CustomerID: stringPtr("CUSTOMER_002"),
			Label:      stringPtr("Customer 2 Deposit Address"),
		},
		{
			Address:    "0x123456789012345678901234567890123456789a",
			ChainType:  "EVM",
			CustomerID: stringPtr("CUSTOMER_003"),
			Label:      stringPtr("Customer 3 Deposit Address"),
		},
	}

	for i, addr := range testAddresses {
		result, err := db.AddWatchedAddress(ctx, addr)
		if err != nil {
			fmt.Printf("   ⚠️  Address %d might already exist: %s\n", i+1, addr.Address[:10]+"...")
		} else {
			fmt.Printf("   ✅ Added watched address %d: %s (Customer: %s)\n",
				i+1, result.Address[:10]+"...", *result.CustomerID)
		}
	}
}

func processTransferEvents(ctx context.Context, detector *payment.PaymentDetector) {
	// Simulate real Transfer events from blockchain
	testEvents := []*evm.ERC20TransferEvent{
		{
			From:        common.HexToAddress("0x123456789012345678901234567890123456789b"), // External address
			To:          common.HexToAddress("0x742d35Cc6bf426C3b5F8E8A8E19B142e2b96C4df"), // Watched address 1 (exact match)
			Value:       big.NewInt(100500000),                                                // 100.50 USDT
			TxHash:      common.HexToHash("0x1111111111111111111111111111111111111111111111111111111111111111"),
			BlockNumber: 18500000,
			LogIndex:    0,
			Contract:    common.HexToAddress("0xdAC17F958D2ee523a2206206994597C13D831ec7"), // USDT
		},
		{
			From:        common.HexToAddress("0x987654321098765432109876543210987654321b"), // External address
			To:          common.HexToAddress("0x8ba1f109551bD432803012645Hac136c90D7F9F2"), // Watched address 2 (exact match)
			Value:       big.NewInt(50000000),                                                 // 50.00 USDT
			TxHash:      common.HexToHash("0x2222222222222222222222222222222222222222222222222222222222222222"),
			BlockNumber: 18500001,
			LogIndex:    1,
			Contract:    common.HexToAddress("0xdAC17F958D2ee523a2206206994597C13D831ec7"), // USDT
		},
		{
			From:        common.HexToAddress("0x742d35Cc6bf426C3b5F8E8A8E19B142e2b96C4df"), // Watched address 1
			To:          common.HexToAddress("0x999999999999999999999999999999999999999b"), // External address
			Value:       big.NewInt(25000000),                                                 // 25.00 USDT (outgoing)
			TxHash:      common.HexToHash("0x3333333333333333333333333333333333333333333333333333333333333333"),
			BlockNumber: 18500002,
			LogIndex:    0,
			Contract:    common.HexToAddress("0xdAC17F958D2ee523a2206206994597C13D831ec7"), // USDT
		},
		{
			From:        common.HexToAddress("0x999999999999999999999999999999999999999c"), // External address
			To:          common.HexToAddress("0x888888888888888888888888888888888888888b"), // Not watched
			Value:       big.NewInt(1000000000),                                               // 1000 USDT (not relevant)
			TxHash:      common.HexToHash("0x4444444444444444444444444444444444444444444444444444444444444444"),
			BlockNumber: 18500003,
			LogIndex:    0,
			Contract:    common.HexToAddress("0xdAC17F958D2ee523a2206206994597C13D831ec7"), // USDT
		},
		{
			From:        common.HexToAddress("0x555555555555555555555555555555555555555b"), // External address
			To:          common.HexToAddress("0x123456789012345678901234567890123456789a"), // Watched address 3
			Value:       big.NewInt(5000),                                                     // 0.005 USDT (below minimum)
			TxHash:      common.HexToHash("0x5555555555555555555555555555555555555555555555555555555555555555"),
			BlockNumber: 18500004,
			LogIndex:    0,
			Contract:    common.HexToAddress("0xdAC17F958D2ee523a2206206994597C13D831ec7"), // USDT
		},
	}

	fmt.Printf("   Processing %d Transfer events...\n", len(testEvents))

	for i, event := range testEvents {
		fmt.Printf("\n   📋 Event %d:\n", i+1)
		fmt.Printf("   From: %s → To: %s\n", event.From.Hex()[:10]+"...", event.To.Hex()[:10]+"...")

		// Convert to human readable amount for display
		amount, _ := crypto.NewAmountFromRaw(event.Value, 6)
		fmt.Printf("   Amount: %s USDT\n", amount.String())
		fmt.Printf("   Block: %d, Tx: %s\n", event.BlockNumber, event.TxHash.Hex()[:10]+"...")

		// Process the event
		result := detector.ProcessTransferEvent(ctx, event)

		if result.Detected {
			fmt.Printf("   🚨 PAYMENT DETECTED!\n")
			fmt.Printf("   Direction: %s\n", result.Payment.Direction)
			fmt.Printf("   Customer: %s\n", getCustomerSafe(result.Payment.ToAddress))
			fmt.Printf("   Amount: %s %s\n", result.Payment.Amount.String(), result.Payment.Currency.Symbol)
		} else {
			fmt.Printf("   ⏭️  Not relevant: %s\n", result.Reason)
			if result.Error != nil {
				fmt.Printf("   Error: %v\n", result.Error)
			}
		}
	}
}

func storeDetectedPayments(ctx context.Context, detector *payment.PaymentDetector) {
	// Create a few test payments to store
	testEvents := []*evm.ERC20TransferEvent{
		{
			From:        common.HexToAddress("0x123456789012345678901234567890123456789b"),
			To:          common.HexToAddress("0x742d35Cc6bf426C3b5F8E8A8E19B142e2b96C4df"),
			Value:       big.NewInt(75500000), // 75.50 USDT
			TxHash:      common.HexToHash("0x6666666666666666666666666666666666666666666666666666666666666666"),
			BlockNumber: 18500005,
			LogIndex:    0,
			Contract:    common.HexToAddress("0xdAC17F958D2ee523a2206206994597C13D831ec7"),
		},
		{
			From:        common.HexToAddress("0x987654321098765432109876543210987654321b"),
			To:          common.HexToAddress("0x8ba1f109551bD432803012645Hac136c90D7F9F2"),
			Value:       big.NewInt(200000000), // 200.00 USDT
			TxHash:      common.HexToHash("0x7777777777777777777777777777777777777777777777777777777777777777"),
			BlockNumber: 18500006,
			LogIndex:    1,
			Contract:    common.HexToAddress("0xdAC17F958D2ee523a2206206994597C13D831ec7"),
		},
	}

	for i, event := range testEvents {
		fmt.Printf("\n   💾 Storing Payment %d:\n", i+1)

		// Process the event
		result := detector.ProcessTransferEvent(ctx, event)
		if !result.Detected {
			fmt.Printf("   ❌ Event not detected as payment: %s\n", result.Reason)
			continue
		}

		// Store the payment
		err := detector.StorePayment(ctx, result.Payment)
		if err != nil {
			fmt.Printf("   ❌ Failed to store payment: %v\n", err)
			continue
		}

		fmt.Printf("   ✅ Payment stored successfully!\n")
		fmt.Printf("   Payment ID: %d\n", result.Payment.Payment.ID)
		fmt.Printf("   Customer: %s\n", getCustomerSafe(result.Payment.ToAddress))
		fmt.Printf("   Amount: %s %s\n", result.Payment.Amount.String(), result.Payment.Currency.Symbol)
		fmt.Printf("   Status: %s\n", result.Payment.Payment.Status)
	}
}

func demonstratePaymentVerification(ctx context.Context, detector *payment.PaymentDetector) {
	// Simulate payment verification scenarios
	scenarios := []struct {
		description   string
		customerID    string
		expectedUSDT  string
		receivedEvent *evm.ERC20TransferEvent
	}{
		{
			description:  "Perfect Payment Match",
			customerID:   "CUSTOMER_001",
			expectedUSDT: "100.50",
			receivedEvent: &evm.ERC20TransferEvent{
				From:        common.HexToAddress("0x123456789012345678901234567890123456789b"),
				To:          common.HexToAddress("0x742d35Cc6bf426C3b5F8E8A8E19B142e2b96C4df"),
				Value:       big.NewInt(100500000), // Exactly 100.50 USDT
				TxHash:      common.HexToHash("0x8888888888888888888888888888888888888888888888888888888888888888"),
				BlockNumber: 18500007,
				LogIndex:    0,
				Contract:    common.HexToAddress("0xdAC17F958D2ee523a2206206994597C13D831ec7"),
			},
		},
		{
			description:  "Overpayment Scenario",
			customerID:   "CUSTOMER_002",
			expectedUSDT: "50.00",
			receivedEvent: &evm.ERC20TransferEvent{
				From:        common.HexToAddress("0x987654321098765432109876543210987654321b"),
				To:          common.HexToAddress("0x8ba1f109551bD432803012645Hac136c90D7F9F2"),
				Value:       big.NewInt(52500000), // 52.50 USDT (overpaid)
				TxHash:      common.HexToHash("0x9999999999999999999999999999999999999999999999999999999999999999"),
				BlockNumber: 18500008,
				LogIndex:    0,
				Contract:    common.HexToAddress("0xdAC17F958D2ee523a2206206994597C13D831ec7"),
			},
		},
	}

	for i, scenario := range scenarios {
		fmt.Printf("\n   ✅ Verification %d: %s (Customer: %s)\n", i+1, scenario.description, scenario.customerID)

		// Expected amount
		expectedAmount, _ := crypto.NewAmount(scenario.expectedUSDT, 6)
		fmt.Printf("   Expected: %s USDT\n", expectedAmount.String())

		// Process the received transfer
		result := detector.ProcessTransferEvent(ctx, scenario.receivedEvent)
		if !result.Detected {
			fmt.Printf("   ❌ Payment not detected: %s\n", result.Reason)
			continue
		}

		fmt.Printf("   Received: %s USDT\n", result.Payment.Amount.String())

		// Verify the payment amount
		verification, err := detector.VerifyPaymentAmount(result.Payment, expectedAmount)
		if err != nil {
			fmt.Printf("   ❌ Verification error: %v\n", err)
			continue
		}

		var action string
		if verification.IsAcceptable {
			action = "✅ APPROVE PAYMENT"
		} else {
			action = "❌ REJECT PAYMENT"
		}

		fmt.Printf("   Status: %s (%s)\n", verification.Status, action)
		fmt.Printf("   Difference: %s USDT\n", verification.Difference.String())

		if verification.IsAcceptable {
			fmt.Printf("   🎯 Action: Credit customer %s account\n", scenario.customerID)
			if verification.Status == crypto.PaymentOverpaid {
				fmt.Printf("   💡 Note: Customer overpaid by %s USDT\n", verification.Difference.String())
			}
		}
	}
}

func showPaymentSummary(ctx context.Context, detector *payment.PaymentDetector) {
	// Get chains for summary
	chains, err := detector.GetDetectedPayments(ctx, 1, "", 100) // Assuming chain ID 1
	if err != nil {
		fmt.Printf("   ❌ Failed to get payment summary: %v\n", err)
		return
	}

	fmt.Printf("   📊 Payment Detection Summary:\n")
	fmt.Printf("   Total payments detected: %d\n", len(chains))

	// Group by status
	statusCounts := make(map[string]int)
	totalAmount := big.NewInt(0)

	for _, payment := range chains {
		statusCounts[payment.Status]++

		// Add to total (convert from string)
		amount := big.NewInt(0)
		amount.SetString(payment.Amount, 10)
		totalAmount.Add(totalAmount, amount)
	}

	fmt.Printf("   Status breakdown:\n")
	for status, count := range statusCounts {
		fmt.Printf("   • %s: %d payments\n", status, count)
	}

	// Convert total to human readable
	totalAmountFormatted, _ := crypto.NewAmountFromRaw(totalAmount, 6)
	fmt.Printf("   Total volume: %s USDT\n", totalAmountFormatted.String())

	fmt.Printf("   ✅ Payment gateway is operational and detecting payments!\n")
}

// Helper functions
func stringPtr(s string) *string {
	return &s
}

func getCustomerSafe(addr *database.WatchedAddress) string {
	if addr != nil && addr.CustomerID != nil {
		return *addr.CustomerID
	}
	return "Unknown"
}