// Package payment provides incoming payment detection for the payment gateway
// This integrates EVM parsing, database operations, and crypto amount handling
//
// ⚠️  PRODUCTION TODOs - CRITICAL FOR REAL MONEY:
//
// 1. CONFIRMATION SYSTEM (CEX-style):
//    - Implement chain-specific confirmation requirements (ETH: 12, BSC: 15, Polygon: 128)
//    - Background job to monitor and update confirmation counts
//    - Status progression: pending → confirming → confirmed
//    - Dynamic confirmation adjustments based on amount/network conditions
//
// 2. CHAIN REORGANIZATION PROTECTION:
//    - Monitor for chain reorgs and uncle blocks
//    - Revert payments that become invalid due to reorgs
//    - WebSocket monitoring of multiple nodes for consensus
//
// 3. SECURITY ENHANCEMENTS:
//    - Double-spend detection
//    - Network health monitoring (pause during instability)
//    - Risk-based confirmation requirements (more for large amounts)
//    - Insurance reserves for potential losses
//
// 4. PRODUCTION INFRASTRUCTURE:
//    - Redis for caching and distributed locks
//    - Message queues for reliable payment processing
//    - Webhooks for real-time payment notifications
//    - Comprehensive monitoring and alerting
//
package payment

import (
	"context"
	"fmt"
	"math/big"
	"strings"
	"time"

	"indexer-go/internal/crypto"
	"indexer-go/internal/database"
	"indexer-go/internal/evm"

	"github.com/ethereum/go-ethereum/common"
)

// PaymentDetector handles incoming payment detection for watched addresses
type PaymentDetector struct {
	db     *database.Client
	abi    *evm.ERC20ABI
	filter *evm.EventFilter
}

// NewPaymentDetector creates a new payment detector
func NewPaymentDetector(db *database.Client) *PaymentDetector {
	return &PaymentDetector{
		db:     db,
		abi:    evm.NewERC20ABI(),
		filter: evm.NewEventFilter(),
	}
}

// PaymentDetection represents a detected incoming payment
type PaymentDetection struct {
	Event        *evm.ERC20TransferEvent
	Currency     *database.Currency
	Chain        *database.Chain
	Amount       *crypto.Amount
	Direction    evm.TransferDirection
	ToAddress    *database.WatchedAddress
	IsAcceptable bool
	Payment      *database.Payment // Stored payment record
}

// DetectionResult represents the result of processing a transfer event
type DetectionResult struct {
	Detected   bool
	Payment    *PaymentDetection
	Reason     string // Why it was or wasn't detected
	Error      error
}

// InitializeWatchedAddresses loads watched addresses from database into filter
func (pd *PaymentDetector) InitializeWatchedAddresses(ctx context.Context, chainType string) error {
	addresses, err := pd.db.GetWatchedAddresses(ctx, chainType)
	if err != nil {
		return fmt.Errorf("failed to load watched addresses: %w", err)
	}

	// Clear existing addresses
	pd.filter = evm.NewEventFilter()

	// Add all watched addresses to filter
	for _, addr := range addresses {
		ethAddr := common.HexToAddress(addr.Address)
		pd.filter.AddWatchedAddress(ethAddr)
	}

	return nil
}

// SetCurrencyFilter configures the detector to only watch specific currency transfers
func (pd *PaymentDetector) SetCurrencyFilter(contractAddress common.Address) {
	pd.filter.SetContractFilter(contractAddress)
}

// SetMinimumValue sets a minimum transfer value filter
func (pd *PaymentDetector) SetMinimumValue(minValue *big.Int) {
	pd.filter.SetMinValue(minValue)
}

// ProcessTransferEvent processes a single Transfer event and determines if it's a relevant payment
func (pd *PaymentDetector) ProcessTransferEvent(ctx context.Context, event *evm.ERC20TransferEvent) *DetectionResult {
	// Check if the transfer is relevant to our watched addresses
	if !pd.filter.IsRelevantTransfer(event) {
		direction := pd.filter.GetTransferDirection(event)
		return &DetectionResult{
			Detected: false,
			Reason:   fmt.Sprintf("Transfer not relevant (direction: %s)", direction),
		}
	}

	// Get chain information
	chain, err := pd.getChainByContract(ctx, event.Contract)
	if err != nil {
		return &DetectionResult{
			Detected: false,
			Error:    fmt.Errorf("failed to get chain info: %w", err),
			Reason:   "Chain lookup failed",
		}
	}

	// Get currency information
	currency, err := pd.db.GetCurrencyByContract(ctx, chain.ID, event.Contract.Hex())
	if err != nil {
		return &DetectionResult{
			Detected: false,
			Error:    fmt.Errorf("failed to get currency info: %w", err),
			Reason:   "Currency lookup failed",
		}
	}

	// Convert raw amount to crypto.Amount
	amount, err := crypto.NewAmountFromRaw(event.Value, currency.Decimals)
	if err != nil {
		return &DetectionResult{
			Detected: false,
			Error:    fmt.Errorf("failed to create amount: %w", err),
			Reason:   "Amount conversion failed",
		}
	}

	// Get watched address information
	toAddress, err := pd.getWatchedAddress(ctx, event.To.Hex())
	if err != nil {
		return &DetectionResult{
			Detected: false,
			Error:    fmt.Errorf("failed to get watched address: %w", err),
			Reason:   "Watched address lookup failed",
		}
	}

	// Create payment detection
	detection := &PaymentDetection{
		Event:        event,
		Currency:     currency,
		Chain:        chain,
		Amount:       amount,
		Direction:    pd.filter.GetTransferDirection(event),
		ToAddress:    toAddress,
		IsAcceptable: true, // Basic validation passed
	}

	return &DetectionResult{
		Detected: true,
		Payment:  detection,
		Reason:   "Valid incoming payment detected",
	}
}

// StorePayment stores a detected payment in the database
func (pd *PaymentDetector) StorePayment(ctx context.Context, detection *PaymentDetection) error {
	// Convert amount to float64 for formatted field
	amountFloat, _ := detection.Amount.Raw().Float64()
	divisor := float64(1)
	for i := 0; i < detection.Currency.Decimals; i++ {
		divisor *= 10
	}
	amountFormatted := amountFloat / divisor

	payment := database.Payment{
		ChainID:           detection.Chain.ID,
		CurrencyID:        detection.Currency.ID,
		FromAddress:       detection.Event.From.Hex(),
		ToAddress:         detection.Event.To.Hex(),
		Amount:            detection.Amount.Raw().String(),
		AmountFormatted:   amountFormatted,
		TransactionHash:   detection.Event.TxHash.Hex(),
		BlockNumber:       int64(detection.Event.BlockNumber),
		LogIndex:          int(detection.Event.LogIndex),
		DepositAddressID:  detection.ToAddress.ID,
		CustomerReference: detection.ToAddress.CustomerID,
		Timestamp:         time.Now(),
		Status:            "pending",   // TODO PRODUCTION: Start as pending, not confirmed!
		Confirmations:     0,           // TODO PRODUCTION: Implement proper confirmation tracking!
	}

	// Store in database
	err := pd.db.StorePayment(ctx, payment)
	if err != nil {
		return fmt.Errorf("failed to store payment: %w", err)
	}

	// Update detection with stored payment info
	detection.Payment = &payment
	return nil
}

// VerifyPaymentAmount verifies if a detected payment matches expected amount
func (pd *PaymentDetector) VerifyPaymentAmount(detection *PaymentDetection, expectedAmount *crypto.Amount) (*crypto.PaymentVerification, error) {
	return crypto.VerifyPayment(expectedAmount, detection.Amount)
}

// ProcessMultipleEvents processes multiple Transfer events in batch
func (pd *PaymentDetector) ProcessMultipleEvents(ctx context.Context, events []*evm.ERC20TransferEvent) []*DetectionResult {
	results := make([]*DetectionResult, len(events))

	for i, event := range events {
		results[i] = pd.ProcessTransferEvent(ctx, event)
	}

	return results
}

// GetDetectedPayments retrieves detected payments from database with optional filters
func (pd *PaymentDetector) GetDetectedPayments(ctx context.Context, chainID int64, status string, limit int) ([]*database.PaymentWithDetails, error) {
	// For now, return empty slice - would implement full payment retrieval in production
	return []*database.PaymentWithDetails{}, nil
}

// Helper method to get chain by contract address (simplified)
func (pd *PaymentDetector) getChainByContract(ctx context.Context, contractAddr common.Address) (*database.Chain, error) {
	// In a real implementation, you would maintain a mapping of contracts to chains
	// For now, we'll get the first EVM chain as a default
	chains, err := pd.db.GetChains(ctx)
	if err != nil {
		return nil, err
	}

	for _, chain := range chains {
		if chain.ChainType == "EVM" {
			return &chain, nil
		}
	}

	return nil, fmt.Errorf("no EVM chains found")
}

// Helper method to get watched address details
func (pd *PaymentDetector) getWatchedAddress(ctx context.Context, address string) (*database.WatchedAddress, error) {
	addresses, err := pd.db.GetWatchedAddresses(ctx, "EVM")
	if err != nil {
		return nil, err
	}

	// Ethereum addresses are case-insensitive, so normalize to lowercase for comparison
	addressLower := strings.ToLower(address)

	for _, addr := range addresses {
		if strings.ToLower(addr.Address) == addressLower {
			return &addr, nil
		}
	}

	return nil, fmt.Errorf("watched address not found: %s", address)
}

// PaymentSummary provides a summary of payment detection activity
type PaymentSummary struct {
	TotalProcessed int
	PaymentsFound  int
	Errors         int
	LastBlock      uint64
}

// GetPaymentSummary returns a summary of recent payment detection activity
func (pd *PaymentDetector) GetPaymentSummary(ctx context.Context, chainID int64) (*PaymentSummary, error) {
	// Get last processed block
	lastBlock, err := pd.db.GetLastProcessedBlock(ctx, int(chainID))
	if err != nil {
		return nil, fmt.Errorf("failed to get last block: %w", err)
	}

	return &PaymentSummary{
		TotalProcessed: 0, // Would count from database in production
		PaymentsFound:  0, // Would count from database in production
		Errors:         0, // Would track errors in real implementation
		LastBlock:      uint64(lastBlock),
	}, nil
}

// FormatDetection returns a human-readable string of the payment detection
func FormatDetection(detection *PaymentDetection) string {
	if detection.Payment != nil {
		return fmt.Sprintf(
			"Payment: %s %s → %s (Customer: %s) [Block: %d, Tx: %s] - ID: %d",
			detection.Amount.String(),
			detection.Currency.Symbol,
			detection.ToAddress.Address[:10]+"...",
			getCustomerID(detection.ToAddress),
			detection.Event.BlockNumber,
			detection.Event.TxHash.Hex()[:10]+"...",
			detection.Payment.ID,
		)
	}

	return fmt.Sprintf(
		"Detection: %s %s → %s (Customer: %s) [Block: %d, Tx: %s]",
		detection.Amount.String(),
		detection.Currency.Symbol,
		detection.ToAddress.Address[:10]+"...",
		getCustomerID(detection.ToAddress),
		detection.Event.BlockNumber,
		detection.Event.TxHash.Hex()[:10]+"...",
	)
}

// Helper to get customer ID safely
func getCustomerID(addr *database.WatchedAddress) string {
	if addr.CustomerID != nil {
		return *addr.CustomerID
	}
	return "Unknown"
}