// Package evm provides Ethereum Virtual Machine utilities
// This package handles ABI encoding/decoding and event parsing
package evm

import (
	"encoding/hex"
	"fmt"
	"math/big"
	"strings"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

// ERC20TransferEvent represents a parsed ERC20 Transfer event
type ERC20TransferEvent struct {
	From        common.Address // The sender address
	To          common.Address // The recipient address
	Value       *big.Int       // The amount transferred (raw, no decimals)
	TxHash      common.Hash    // Transaction hash
	BlockNumber uint64         // Block number
	LogIndex    uint          // Log index within the transaction
	Contract    common.Address // The ERC20 contract address
}

// TransferEventSignature is the keccak256 hash of "Transfer(address,address,uint256)"
// This is the topic[0] for all ERC20 Transfer events
var TransferEventSignature = crypto.Keccak256Hash([]byte("Transfer(address,address,uint256)"))


// ERC20ABI contains the minimal ABI definition for ERC20 Transfer events
type ERC20ABI struct {
	TransferEventTopic common.Hash
}

// NewERC20ABI creates a new ERC20 ABI parser
func NewERC20ABI() *ERC20ABI {
	return &ERC20ABI{
		TransferEventTopic: TransferEventSignature,
	}
}

// IsTransferEvent checks if a log is an ERC20 Transfer event
func (abi *ERC20ABI) IsTransferEvent(topics []common.Hash) bool {
	// Transfer events have exactly 3 topics:
	// topics[0] = Transfer event signature
	// topics[1] = from address (indexed)
	// topics[2] = to address (indexed)
	// data = value (not indexed)
	return len(topics) == 3 && topics[0] == abi.TransferEventTopic
}

// ParseTransferEvent parses a raw Ethereum log into an ERC20TransferEvent
func (abi *ERC20ABI) ParseTransferEvent(
	contract common.Address,
	topics []common.Hash,
	data []byte,
	txHash common.Hash,
	blockNumber uint64,
	logIndex uint,
) (*ERC20TransferEvent, error) {
	// Validate this is a Transfer event
	if !abi.IsTransferEvent(topics) {
		return nil, fmt.Errorf("not a Transfer event: expected 3 topics with Transfer signature")
	}

	// Parse indexed parameters from topics
	// topics[1] = from address (padded to 32 bytes)
	// topics[2] = to address (padded to 32 bytes)
	fromAddr := common.BytesToAddress(topics[1].Bytes())
	toAddr := common.BytesToAddress(topics[2].Bytes())

	// Parse non-indexed parameter from data
	// data = value (uint256, 32 bytes)
	if len(data) != 32 {
		return nil, fmt.Errorf("invalid data length: expected 32 bytes, got %d", len(data))
	}

	value := big.NewInt(0).SetBytes(data)

	return &ERC20TransferEvent{
		From:        fromAddr,
		To:          toAddr,
		Value:       value,
		TxHash:      txHash,
		BlockNumber: blockNumber,
		LogIndex:    logIndex,
		Contract:    contract,
	}, nil
}

// EventFilter provides filtering capabilities for Transfer events
type EventFilter struct {
	WatchedAddresses map[common.Address]bool // Set of addresses to watch
	ContractAddress  *common.Address         // Optional: filter by specific contract
	MinValue         *big.Int                // Optional: minimum transfer value
}

// NewEventFilter creates a new event filter
func NewEventFilter() *EventFilter {
	return &EventFilter{
		WatchedAddresses: make(map[common.Address]bool),
	}
}

// AddWatchedAddress adds an address to watch for incoming transfers
func (f *EventFilter) AddWatchedAddress(addr common.Address) {
	f.WatchedAddresses[addr] = true
}

// AddWatchedAddresses adds multiple addresses to watch
func (f *EventFilter) AddWatchedAddresses(addresses []common.Address) {
	for _, addr := range addresses {
		f.AddWatchedAddress(addr)
	}
}

// SetContractFilter sets a specific contract to filter by
func (f *EventFilter) SetContractFilter(contract common.Address) {
	f.ContractAddress = &contract
}

// SetMinValue sets a minimum transfer value filter
func (f *EventFilter) SetMinValue(minValue *big.Int) {
	f.MinValue = big.NewInt(0).Set(minValue)
}

// IsRelevantTransfer checks if a Transfer event is relevant based on filter criteria
func (f *EventFilter) IsRelevantTransfer(event *ERC20TransferEvent) bool {
	// Check if contract matches filter (if set)
	if f.ContractAddress != nil && event.Contract != *f.ContractAddress {
		return false
	}

	// Check if 'to' address is in our watched addresses (incoming transfer)
	if !f.WatchedAddresses[event.To] {
		return false
	}

	// Check minimum value (if set)
	if f.MinValue != nil && event.Value.Cmp(f.MinValue) < 0 {
		return false
	}

	return true
}

// TransferDirection represents the direction of a transfer relative to watched addresses
type TransferDirection string

const (
	DirectionIncoming TransferDirection = "incoming" // To a watched address
	DirectionOutgoing TransferDirection = "outgoing" // From a watched address
	DirectionInternal TransferDirection = "internal" // Between watched addresses
	DirectionIgnored  TransferDirection = "ignored"  // Not relevant to watched addresses
)

// GetTransferDirection determines the direction of a transfer
func (f *EventFilter) GetTransferDirection(event *ERC20TransferEvent) TransferDirection {
	fromWatched := f.WatchedAddresses[event.From]
	toWatched := f.WatchedAddresses[event.To]

	switch {
	case fromWatched && toWatched:
		return DirectionInternal
	case toWatched:
		return DirectionIncoming
	case fromWatched:
		return DirectionOutgoing
	default:
		return DirectionIgnored
	}
}

// FormatTransferEvent returns a human-readable string representation
func FormatTransferEvent(event *ERC20TransferEvent, decimals int) string {
	// Convert value to human-readable format
	divisor := big.NewInt(10)
	divisor.Exp(divisor, big.NewInt(int64(decimals)), nil)

	wholePart := big.NewInt(0)
	remainder := big.NewInt(0)
	wholePart.DivMod(event.Value, divisor, remainder)

	// Format with decimals
	valueStr := wholePart.String()
	if decimals > 0 && remainder.Cmp(big.NewInt(0)) > 0 {
		remainderStr := remainder.String()
		// Pad with leading zeros
		for len(remainderStr) < decimals {
			remainderStr = "0" + remainderStr
		}
		// Remove trailing zeros
		remainderStr = strings.TrimRight(remainderStr, "0")
		if remainderStr != "" {
			valueStr += "." + remainderStr
		}
	}

	return fmt.Sprintf(
		"Transfer: %s → %s (%s tokens) [Block: %d, Tx: %s]",
		event.From.Hex()[:10]+"...",
		event.To.Hex()[:10]+"...",
		valueStr,
		event.BlockNumber,
		event.TxHash.Hex()[:10]+"...",
	)
}

// ValidateERC20Address checks if an address could be a valid ERC20 contract
func ValidateERC20Address(addr common.Address) error {
	// Check for zero address
	if addr == (common.Address{}) {
		return fmt.Errorf("zero address is not a valid ERC20 contract")
	}

	// ERC20 contracts should not be EOA addresses (this is just a basic check)
	// In practice, you'd want to check if the address has code deployed
	return nil
}

// CreateTransferTopics creates the topics array for filtering Transfer events
func CreateTransferTopics(fromAddr, toAddr *common.Address) [][]common.Hash {
	topics := make([][]common.Hash, 3)

	// Topic 0: Transfer event signature (required)
	topics[0] = []common.Hash{TransferEventSignature}

	// Topic 1: from address (optional filter)
	if fromAddr != nil {
		topics[1] = []common.Hash{common.BytesToHash(fromAddr.Bytes())}
	}

	// Topic 2: to address (optional filter)
	if toAddr != nil {
		topics[2] = []common.Hash{common.BytesToHash(toAddr.Bytes())}
	}

	return topics
}

// ParseHexToAddress safely parses a hex string to an Ethereum address
func ParseHexToAddress(hexStr string) (common.Address, error) {
	if !strings.HasPrefix(hexStr, "0x") {
		return common.Address{}, fmt.Errorf("address must start with 0x")
	}

	if len(hexStr) != 42 { // 0x + 40 hex characters
		return common.Address{}, fmt.Errorf("invalid address length: expected 42 characters, got %d", len(hexStr))
	}

	// Validate hex encoding
	_, err := hex.DecodeString(hexStr[2:])
	if err != nil {
		return common.Address{}, fmt.Errorf("invalid hex encoding: %v", err)
	}

	return common.HexToAddress(hexStr), nil
}