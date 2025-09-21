// Package main demonstrates ERC20 Transfer event parsing
// This shows how to parse real Transfer events for payment gateway use
package main

import (
	"fmt"
	"math/big"

	"indexer-go/internal/crypto"
	"indexer-go/internal/evm"

	"github.com/ethereum/go-ethereum/common"
)

func main() {
	fmt.Println("🎯 ERC20 Transfer Event Parser Demo")
	fmt.Println("==================================")

	// STEP 1: Create ABI parser and event filter
	fmt.Println("\n🔧 STEP 1: Setting up ERC20 Parser")
	setupParser()

	// STEP 2: Parse real Transfer events
	fmt.Println("\n📋 STEP 2: Parsing Transfer Events")
	parseRealTransferEvents()

	// STEP 3: Filter events for payment gateway
	fmt.Println("\n🎯 STEP 3: Payment Gateway Filtering")
	demonstratePaymentFiltering()

	// STEP 4: Integration with crypto amounts
	fmt.Println("\n💰 STEP 4: Crypto Amount Integration")
	demonstrateCryptoIntegration()

	// STEP 5: Real-world payment scenarios
	fmt.Println("\n🏦 STEP 5: Payment Scenarios")
	demonstratePaymentScenarios()

	fmt.Println("\n🎉 ERC20 parser demo complete!")
}

func setupParser() {
	// Create ABI parser
	_ = evm.NewERC20ABI()
	fmt.Printf("   ✅ Created ERC20 ABI parser\n")
	fmt.Printf("   📝 Transfer event signature: %s\n", evm.TransferEventSignature.Hex())

	// Create event filter
	filter := evm.NewEventFilter()

	// Add some watched addresses (payment gateway deposit addresses)
	watchedAddresses := []string{
		"0x742d35Cc6bf426C3b5F8E8A8E19B142e2b96C4df", // Customer 1 deposit address
		"0x8ba1f109551bD432803012645Hac136c90D7F9F2", // Customer 2 deposit address
		"0x123456789012345678901234567890123456789a", // Customer 3 deposit address
	}

	for i, addrStr := range watchedAddresses {
		addr := common.HexToAddress(addrStr)
		filter.AddWatchedAddress(addr)
		fmt.Printf("   👁️  Added watched address %d: %s\n", i+1, addr.Hex()[:10]+"...")
	}

	// Set USDT contract filter
	usdtContract := common.HexToAddress("0xdAC17F958D2ee523a2206206994597C13D831ec7")
	filter.SetContractFilter(usdtContract)
	fmt.Printf("   🪙 Filtering for USDT contract: %s\n", usdtContract.Hex()[:10]+"...")

	// Set minimum value (1 USDT = 1,000,000 in raw units)
	minValue := big.NewInt(1000000)
	filter.SetMinValue(minValue)
	fmt.Printf("   💵 Minimum value filter: 1.0 USDT\n")
}

func parseRealTransferEvents() {
	abi := evm.NewERC20ABI()

	// Simulate real Transfer event data from Ethereum logs
	realEvents := []struct {
		description string
		contract    string
		topics      []string
		data        string
		txHash      string
		blockNumber uint64
		logIndex    uint
	}{
		{
			description: "USDT Transfer: 100.50 USDT",
			contract:    "0xdAC17F958D2ee523a2206206994597C13D831ec7",
			topics: []string{
				"0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef", // Transfer signature
				"0x000000000000000000000000742d35cc6bf426c3b5f8e8a8e19b142e2b96c4df", // from
				"0x0000000000000000000000008ba1f109551bd432803012645hac136c90d7f9f2", // to
			},
			data:        "0x0000000000000000000000000000000000000000000000000000000005fdfaa0", // 100.50 USDT (100,500,000)
			txHash:      "0x1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef",
			blockNumber: 18500000,
			logIndex:    2,
		},
		{
			description: "USDT Transfer: 25.123456 USDT",
			contract:    "0xdAC17F958D2ee523a2206206994597C13D831ec7",
			topics: []string{
				"0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef",
				"0x000000000000000000000000123456789012345678901234567890123456789a",
				"0x000000000000000000000000742d35cc6bf426c3b5f8e8a8e19b142e2b96c4df",
			},
			data:        "0x00000000000000000000000000000000000000000000000000000000017f9f40", // 25.123456 USDT
			txHash:      "0xabcdef1234567890abcdef1234567890abcdef1234567890abcdef1234567890",
			blockNumber: 18500001,
			logIndex:    0,
		},
	}

	for i, eventData := range realEvents {
		fmt.Printf("\n   📋 Event %d: %s\n", i+1, eventData.description)

		// Convert string data to proper types
		contract := common.HexToAddress(eventData.contract)
		txHash := common.HexToHash(eventData.txHash)

		topics := make([]common.Hash, len(eventData.topics))
		for j, topic := range eventData.topics {
			topics[j] = common.HexToHash(topic)
		}

		// Convert hex data to bytes
		data := common.FromHex(eventData.data)

		// Parse the event
		event, err := abi.ParseTransferEvent(
			contract, topics, data, txHash, eventData.blockNumber, eventData.logIndex,
		)
		if err != nil {
			fmt.Printf("   ❌ Error parsing event: %v\n", err)
			continue
		}

		// Display parsed event
		fmt.Printf("   From: %s\n", event.From.Hex())
		fmt.Printf("   To: %s\n", event.To.Hex())
		fmt.Printf("   Value (raw): %s\n", event.Value.String())
		fmt.Printf("   Block: %d, Log: %d\n", event.BlockNumber, event.LogIndex)
		fmt.Printf("   Tx: %s\n", event.TxHash.Hex()[:20]+"...")

		// Format with USDT decimals
		formatted := evm.FormatTransferEvent(event, 6)
		fmt.Printf("   📝 Formatted: %s\n", formatted)
	}
}

func demonstratePaymentFiltering() {
	filter := evm.NewEventFilter()

	// Our watched addresses (payment gateway deposit addresses)
	watchedAddr1 := common.HexToAddress("0x742d35Cc6bf426C3b5F8E8A8E19B142e2b96C4df")
	watchedAddr2 := common.HexToAddress("0x8ba1f109551bD432803012645Hac136c90D7F9F2")
	externalAddr := common.HexToAddress("0x123456789012345678901234567890123456789a")

	filter.AddWatchedAddress(watchedAddr1)
	filter.AddWatchedAddress(watchedAddr2)

	// Set USDT contract filter
	usdtContract := common.HexToAddress("0xdAC17F958D2ee523a2206206994597C13D831ec7")
	filter.SetContractFilter(usdtContract)
	filter.SetMinValue(big.NewInt(1000000)) // 1 USDT minimum

	// Test different transfer scenarios
	testTransfers := []*evm.ERC20TransferEvent{
		{
			From:     externalAddr,
			To:       watchedAddr1,
			Value:    big.NewInt(100500000), // 100.50 USDT
			Contract: usdtContract,
		},
		{
			From:     externalAddr,
			To:       watchedAddr2,
			Value:    big.NewInt(500000), // 0.50 USDT (below minimum)
			Contract: usdtContract,
		},
		{
			From:     watchedAddr1,
			To:       externalAddr,
			Value:    big.NewInt(50000000), // 50 USDT (outgoing)
			Contract: usdtContract,
		},
		{
			From:     watchedAddr1,
			To:       watchedAddr2,
			Value:    big.NewInt(25000000), // 25 USDT (internal)
			Contract: usdtContract,
		},
		{
			From:     externalAddr,
			To:       common.HexToAddress("0x9999999999999999999999999999999999999999"),
			Value:    big.NewInt(1000000000), // 1000 USDT (not watched)
			Contract: usdtContract,
		},
	}

	for i, transfer := range testTransfers {
		fmt.Printf("\n   🔍 Transfer %d:\n", i+1)
		fmt.Printf("   From: %s → To: %s\n", transfer.From.Hex()[:10]+"...", transfer.To.Hex()[:10]+"...")
		fmt.Printf("   Value: %s USDT\n", formatUSDT(transfer.Value))

		direction := filter.GetTransferDirection(transfer)
		isRelevant := filter.IsRelevantTransfer(transfer)

		fmt.Printf("   Direction: %s\n", direction)
		fmt.Printf("   Relevant for payment gateway: %t\n", isRelevant)

		if isRelevant {
			fmt.Printf("   🚨 PAYMENT DETECTED! Process this transfer.\n")
		}
	}
}

func demonstrateCryptoIntegration() {
	// Parse a Transfer event
	transferValue := big.NewInt(100500000) // 100.50 USDT raw value

	fmt.Printf("   Raw transfer value: %s\n", transferValue.String())

	// Convert to our crypto.Amount
	amount, err := crypto.NewAmountFromRaw(transferValue, 6)
	if err != nil {
		fmt.Printf("   ❌ Error creating amount: %v\n", err)
		return
	}

	fmt.Printf("   Crypto amount: %s USDT\n", amount.String())
	fmt.Printf("   Is zero: %t\n", amount.IsZero())

	// Verify against expected payment
	expectedAmount, _ := crypto.NewAmount("100.50", 6)
	cmp, _ := amount.Compare(expectedAmount)

	var status string
	switch cmp {
	case 0:
		status = "EXACT MATCH ✅"
	case 1:
		status = "OVERPAID ✅"
	case -1:
		status = "UNDERPAID ❌"
	}

	fmt.Printf("   Payment verification: %s\n", status)

	// Use payment verification
	verification, err := crypto.VerifyPayment(expectedAmount, amount)
	if err != nil {
		fmt.Printf("   ❌ Error verifying payment: %v\n", err)
		return
	}

	fmt.Printf("   Verification status: %s\n", verification.Status)
	fmt.Printf("   Acceptable: %t\n", verification.IsAcceptable)
	fmt.Printf("   Difference: %s USDT\n", verification.Difference.String())
}

func demonstratePaymentScenarios() {
	scenarios := []struct {
		description   string
		customerID    string
		expectedUSDT  string
		receivedValue *big.Int
	}{
		{
			description:   "Perfect Payment",
			customerID:    "CUST_001",
			expectedUSDT:  "100.50",
			receivedValue: big.NewInt(100500000), // Exactly 100.50 USDT
		},
		{
			description:   "Overpayment (Acceptable)",
			customerID:    "CUST_002",
			expectedUSDT:  "50.00",
			receivedValue: big.NewInt(50010000), // 50.01 USDT (slightly over)
		},
		{
			description:   "Underpayment (Reject)",
			customerID:    "CUST_003",
			expectedUSDT:  "25.00",
			receivedValue: big.NewInt(24990000), // 24.99 USDT (slightly under)
		},
		{
			description:   "Large Overpayment",
			customerID:    "CUST_004",
			expectedUSDT:  "10.00",
			receivedValue: big.NewInt(15000000), // 15.00 USDT (50% overpayment)
		},
	}

	for i, scenario := range scenarios {
		fmt.Printf("\n   💼 Scenario %d: %s (Customer: %s)\n", i+1, scenario.description, scenario.customerID)

		// Expected amount
		expected, _ := crypto.NewAmount(scenario.expectedUSDT, 6)
		fmt.Printf("   Expected: %s USDT\n", expected.String())

		// Received amount from Transfer event
		received, _ := crypto.NewAmountFromRaw(scenario.receivedValue, 6)
		fmt.Printf("   Received: %s USDT\n", received.String())

		// Verify payment
		verification, _ := crypto.VerifyPayment(expected, received)

		var action string
		if verification.IsAcceptable {
			action = "✅ APPROVE PAYMENT"
		} else {
			action = "❌ REJECT PAYMENT"
		}

		fmt.Printf("   Status: %s (%s)\n", verification.Status, action)
		fmt.Printf("   Difference: %s USDT\n", verification.Difference.String())

		// Simulate payment processing action
		if verification.IsAcceptable {
			fmt.Printf("   🎯 Action: Credit customer %s account\n", scenario.customerID)
			if verification.Status == crypto.PaymentOverpaid {
				fmt.Printf("   💡 Note: Customer overpaid by %s USDT\n", verification.Difference.String())
			}
		} else {
			fmt.Printf("   🚫 Action: Send payment insufficient notification\n")
		}
	}
}

// Helper function to format USDT amounts
func formatUSDT(value *big.Int) string {
	amount, _ := crypto.NewAmountFromRaw(value, 6)
	return amount.String()
}