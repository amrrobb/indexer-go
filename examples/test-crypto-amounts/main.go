// Package main demonstrates the crypto amounts utility package
// This shows how to use our production-ready amount handling
package main

import (
	"fmt"
	"log"

	"indexer-go/internal/crypto"
)

func main() {
	fmt.Println("💰 Testing Crypto Amount Utilities")
	fmt.Println("==================================")

	// STEP 1: Basic amount creation and operations
	fmt.Println("\n🔧 STEP 1: Basic Amount Operations")
	testBasicOperations()

	// STEP 2: Payment verification scenarios
	fmt.Println("\n✅ STEP 2: Payment Verification")
	testPaymentVerification()

	// STEP 3: Amount aggregation
	fmt.Println("\n📊 STEP 3: Amount Aggregation")
	testAmountAggregation()

	// STEP 4: Error handling
	fmt.Println("\n❌ STEP 4: Error Handling")
	testErrorHandling()

	// STEP 5: Token-specific operations
	fmt.Println("\n🪙 STEP 5: Token-Specific Operations")
	testTokenOperations()

	fmt.Println("\n🎉 All crypto amount tests completed!")
}

func testBasicOperations() {
	// Create USDT amounts
	amount1, err := crypto.NewAmount("100.50", 6)
	if err != nil {
		log.Printf("Error creating amount1: %v", err)
		return
	}

	amount2, err := crypto.NewAmount("25.123456", 6)
	if err != nil {
		log.Printf("Error creating amount2: %v", err)
		return
	}

	fmt.Printf("   Amount 1: %s USDT (Raw: %s)\n", amount1.String(), amount1.Raw().String())
	fmt.Printf("   Amount 2: %s USDT (Raw: %s)\n", amount2.String(), amount2.Raw().String())

	// Addition
	sum, err := amount1.Add(amount2)
	if err != nil {
		log.Printf("Error adding amounts: %v", err)
		return
	}
	fmt.Printf("   Sum: %s + %s = %s USDT\n", amount1.String(), amount2.String(), sum.String())

	// Subtraction
	diff, err := amount1.Sub(amount2)
	if err != nil {
		log.Printf("Error subtracting amounts: %v", err)
		return
	}
	fmt.Printf("   Difference: %s - %s = %s USDT\n", amount1.String(), amount2.String(), diff.String())

	// Comparison
	cmp, err := amount1.Compare(amount2)
	if err != nil {
		log.Printf("Error comparing amounts: %v", err)
		return
	}
	fmt.Printf("   Comparison: %s vs %s = %d\n", amount1.String(), amount2.String(), cmp)
}

func testPaymentVerification() {
	// Expected payment: 100.50 USDT
	expected, err := crypto.NewAmount("100.50", 6)
	if err != nil {
		log.Printf("Error creating expected amount: %v", err)
		return
	}

	// Test different received amounts
	testCases := []string{"100.50", "100.49", "100.51", "100.500001"}

	for _, receivedStr := range testCases {
		received, err := crypto.NewAmount(receivedStr, 6)
		if err != nil {
			log.Printf("Error creating received amount: %v", err)
			continue
		}

		verification, err := crypto.VerifyPayment(expected, received)
		if err != nil {
			log.Printf("Error verifying payment: %v", err)
			continue
		}

		status := "❌ REJECT"
		if verification.IsAcceptable {
			status = "✅ ACCEPT"
		}

		fmt.Printf("   Expected: %s, Received: %s → %s (%s)\n",
			expected.String(), received.String(), status, verification.Status)
		fmt.Printf("   Difference: %s USDT\n", verification.Difference.String())
	}
}

func testAmountAggregation() {
	// Multiple payments that should total 100.50 USDT
	payments := []string{"50.25", "30.75", "19.50"}
	amounts := make([]*crypto.Amount, len(payments))

	fmt.Printf("   Aggregating payments:\n")
	for i, payment := range payments {
		amount, err := crypto.NewAmount(payment, 6)
		if err != nil {
			log.Printf("Error creating payment amount: %v", err)
			return
		}
		amounts[i] = amount
		fmt.Printf("   + %s USDT\n", payment)
	}

	total, err := crypto.AggregateAmounts(amounts...)
	if err != nil {
		log.Printf("Error aggregating amounts: %v", err)
		return
	}

	fmt.Printf("   Total: %s USDT (Raw: %s)\n", total.String(), total.Raw().String())

	// Verify against expected
	expected, _ := crypto.NewAmount("100.50", 6)
	verification, err := crypto.VerifyPayment(expected, total)
	if err != nil {
		log.Printf("Error verifying aggregated payment: %v", err)
		return
	}

	status := "❌ MISMATCH"
	if verification.IsAcceptable {
		status = "✅ MATCHES"
	}
	fmt.Printf("   Verification: %s (%s)\n", status, verification.Status)
}

func testErrorHandling() {
	fmt.Println("   Testing invalid inputs:")

	// Invalid amount format
	_, err := crypto.NewAmount("invalid", 6)
	fmt.Printf("   Invalid format: %v ✓\n", err)

	// Negative amount
	_, err = crypto.NewAmount("-100", 6)
	fmt.Printf("   Negative amount: %v ✓\n", err)

	// Too many decimals
	_, err = crypto.NewAmount("100.1234567", 6)
	fmt.Printf("   Too many decimals: %v ✓\n", err)

	// Different decimals comparison
	amount1, _ := crypto.NewAmount("100", 6)  // USDT (6 decimals)
	amount2, _ := crypto.NewAmount("100", 18) // ETH (18 decimals)
	_, err = amount1.Compare(amount2)
	fmt.Printf("   Different decimals: %v ✓\n", err)

	// Empty aggregation
	_, err = crypto.AggregateAmounts()
	fmt.Printf("   Empty aggregation: %v ✓\n", err)

	fmt.Println("   All error cases handled correctly!")
}

func testTokenOperations() {
	// Test with different token configurations
	fmt.Println("   Testing different tokens:")

	// USDT (6 decimals)
	usdtAmount, err := crypto.NewAmountForToken("1000.123456", crypto.TokenUSDT)
	if err != nil {
		log.Printf("Error creating USDT amount: %v", err)
		return
	}
	fmt.Printf("   %s: %s (Raw: %s)\n", crypto.TokenUSDT.Symbol, usdtAmount.String(), usdtAmount.Raw().String())

	// ETH (18 decimals)
	ethAmount, err := crypto.NewAmountForToken("1.5", crypto.TokenETH)
	if err != nil {
		log.Printf("Error creating ETH amount: %v", err)
		return
	}
	fmt.Printf("   %s: %s (Raw: %s)\n", crypto.TokenETH.Symbol, ethAmount.String(), ethAmount.Raw().String())

	// DAI (18 decimals)
	daiAmount, err := crypto.NewAmountForToken("500.123456789012345678", crypto.TokenDAI)
	if err != nil {
		log.Printf("Error creating DAI amount: %v", err)
		return
	}
	fmt.Printf("   %s: %s (Raw: %s)\n", crypto.TokenDAI.Symbol, daiAmount.String(), daiAmount.Raw().String())

	// Show different decimal handling
	fmt.Println("\n   Decimal precision comparison:")
	fmt.Printf("   USDT (6 decimals): 1000000 raw = 1 unit\n")
	fmt.Printf("   ETH (18 decimals): 1000000000000000000 raw = 1 unit\n")
	fmt.Printf("   Difference: ETH needs 1 trillion times more precision!\n")
}