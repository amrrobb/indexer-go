package evm

import (
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

func TestTransferEventSignature(t *testing.T) {
	// Known Transfer event signature
	expected := "0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef"

	if TransferEventSignature.Hex() != expected {
		t.Errorf("Transfer event signature = %v, want %v", TransferEventSignature.Hex(), expected)
	}
}

func TestNewERC20ABI(t *testing.T) {
	abi := NewERC20ABI()
	if abi.TransferEventTopic != TransferEventSignature {
		t.Error("ERC20ABI should use correct Transfer event topic")
	}
}

func TestERC20ABI_IsTransferEvent(t *testing.T) {
	abi := NewERC20ABI()

	tests := []struct {
		name   string
		topics []common.Hash
		want   bool
	}{
		{
			name: "valid transfer event",
			topics: []common.Hash{
				TransferEventSignature,
				common.HexToHash("0x000000000000000000000000742d35cc6bf426c3b5f8e8a8e19b142e2b96c4df"),
				common.HexToHash("0x000000000000000000000000742d35cc6bf426c3b5f8e8a8e19b142e2b96c4df"),
			},
			want: true,
		},
		{
			name: "wrong signature",
			topics: []common.Hash{
				common.HexToHash("0x1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef"),
				common.HexToHash("0x000000000000000000000000742d35cc6bf426c3b5f8e8a8e19b142e2b96c4df"),
				common.HexToHash("0x000000000000000000000000742d35cc6bf426c3b5f8e8a8e19b142e2b96c4df"),
			},
			want: false,
		},
		{
			name: "too few topics",
			topics: []common.Hash{
				TransferEventSignature,
				common.HexToHash("0x000000000000000000000000742d35cc6bf426c3b5f8e8a8e19b142e2b96c4df"),
			},
			want: false,
		},
		{
			name: "too many topics",
			topics: []common.Hash{
				TransferEventSignature,
				common.HexToHash("0x000000000000000000000000742d35cc6bf426c3b5f8e8a8e19b142e2b96c4df"),
				common.HexToHash("0x000000000000000000000000742d35cc6bf426c3b5f8e8a8e19b142e2b96c4df"),
				common.HexToHash("0x000000000000000000000000742d35cc6bf426c3b5f8e8a8e19b142e2b96c4df"),
			},
			want: false,
		},
		{
			name:   "empty topics",
			topics: []common.Hash{},
			want:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := abi.IsTransferEvent(tt.topics); got != tt.want {
				t.Errorf("IsTransferEvent() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestERC20ABI_ParseTransferEvent(t *testing.T) {
	abi := NewERC20ABI()

	// Real-world example data
	contract := common.HexToAddress("0xdAC17F958D2ee523a2206206994597C13D831ec7") // USDT
	txHash := common.HexToHash("0x1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef")
	blockNumber := uint64(18500000)
	logIndex := uint(2)

	fromAddr := common.HexToAddress("0x742d35Cc6bf426C3b5F8E8A8E19B142e2b96C4df")
	toAddr := common.HexToAddress("0x8ba1f109551bD432803012645Hac136c90D7F9F2")
	value := big.NewInt(100500000) // 100.50 USDT (6 decimals)

	topics := []common.Hash{
		TransferEventSignature,
		common.BytesToHash(fromAddr.Bytes()),
		common.BytesToHash(toAddr.Bytes()),
	}

	// Value as 32-byte data (big-endian)
	data := make([]byte, 32)
	value.FillBytes(data)

	event, err := abi.ParseTransferEvent(contract, topics, data, txHash, blockNumber, logIndex)
	if err != nil {
		t.Fatalf("ParseTransferEvent() error = %v", err)
	}

	// Verify all fields
	if event.Contract != contract {
		t.Errorf("Contract = %v, want %v", event.Contract, contract)
	}
	if event.From != fromAddr {
		t.Errorf("From = %v, want %v", event.From, fromAddr)
	}
	if event.To != toAddr {
		t.Errorf("To = %v, want %v", event.To, toAddr)
	}
	if event.Value.Cmp(value) != 0 {
		t.Errorf("Value = %v, want %v", event.Value, value)
	}
	if event.TxHash != txHash {
		t.Errorf("TxHash = %v, want %v", event.TxHash, txHash)
	}
	if event.BlockNumber != blockNumber {
		t.Errorf("BlockNumber = %v, want %v", event.BlockNumber, blockNumber)
	}
	if event.LogIndex != logIndex {
		t.Errorf("LogIndex = %v, want %v", event.LogIndex, logIndex)
	}
}

func TestERC20ABI_ParseTransferEvent_Errors(t *testing.T) {
	abi := NewERC20ABI()

	contract := common.HexToAddress("0xdAC17F958D2ee523a2206206994597C13D831ec7")
	txHash := common.HexToHash("0x1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef")

	tests := []struct {
		name   string
		topics []common.Hash
		data   []byte
		want   string
	}{
		{
			name: "invalid topics",
			topics: []common.Hash{
				common.HexToHash("0x1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef"),
				common.HexToHash("0x000000000000000000000000742d35cc6bf426c3b5f8e8a8e19b142e2b96c4df"),
			},
			data: make([]byte, 32),
			want: "not a Transfer event",
		},
		{
			name: "invalid data length",
			topics: []common.Hash{
				TransferEventSignature,
				common.HexToHash("0x000000000000000000000000742d35cc6bf426c3b5f8e8a8e19b142e2b96c4df"),
				common.HexToHash("0x000000000000000000000000742d35cc6bf426c3b5f8e8a8e19b142e2b96c4df"),
			},
			data: make([]byte, 16), // Wrong length
			want: "invalid data length",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := abi.ParseTransferEvent(contract, tt.topics, tt.data, txHash, 1000, 0)
			if err == nil {
				t.Error("Expected error but got none")
				return
			}
			if !contains(err.Error(), tt.want) {
				t.Errorf("Error message = %v, want to contain %v", err.Error(), tt.want)
			}
		})
	}
}

func TestEventFilter(t *testing.T) {
	filter := NewEventFilter()

	addr1 := common.HexToAddress("0x742d35Cc6bf426C3b5F8E8A8E19B142e2b96C4df")
	addr2 := common.HexToAddress("0x8ba1f109551bD432803012645Hac136c90D7F9F2")

	// Test adding watched addresses
	filter.AddWatchedAddress(addr1)
	filter.AddWatchedAddresses([]common.Address{addr2})

	if !filter.WatchedAddresses[addr1] {
		t.Error("Address should be in watched addresses")
	}
	if !filter.WatchedAddresses[addr2] {
		t.Error("Address should be in watched addresses")
	}

	// Test contract filter
	contractAddr := common.HexToAddress("0xdAC17F958D2ee523a2206206994597C13D831ec7")
	filter.SetContractFilter(contractAddr)
	if *filter.ContractAddress != contractAddr {
		t.Error("Contract filter not set correctly")
	}

	// Test min value filter
	minValue := big.NewInt(1000000) // 1 USDT
	filter.SetMinValue(minValue)
	if filter.MinValue.Cmp(minValue) != 0 {
		t.Error("Min value filter not set correctly")
	}
}

func TestEventFilter_IsRelevantTransfer(t *testing.T) {
	filter := NewEventFilter()
	watchedAddr := common.HexToAddress("0x742d35Cc6bf426C3b5F8E8A8E19B142e2b96C4df")
	contractAddr := common.HexToAddress("0xdAC17F958D2ee523a2206206994597C13D831ec7")

	filter.AddWatchedAddress(watchedAddr)
	filter.SetContractFilter(contractAddr)
	filter.SetMinValue(big.NewInt(1000000)) // 1 USDT

	tests := []struct {
		name  string
		event *ERC20TransferEvent
		want  bool
	}{
		{
			name: "relevant incoming transfer",
			event: &ERC20TransferEvent{
				From:     common.HexToAddress("0x8ba1f109551bD432803012645Hac136c90D7F9F2"),
				To:       watchedAddr,
				Value:    big.NewInt(2000000), // 2 USDT
				Contract: contractAddr,
			},
			want: true,
		},
		{
			name: "wrong contract",
			event: &ERC20TransferEvent{
				From:     common.HexToAddress("0x8ba1f109551bD432803012645Hac136c90D7F9F2"),
				To:       watchedAddr,
				Value:    big.NewInt(2000000),
				Contract: common.HexToAddress("0x1234567890123456789012345678901234567890"),
			},
			want: false,
		},
		{
			name: "not watched address",
			event: &ERC20TransferEvent{
				From:     common.HexToAddress("0x8ba1f109551bD432803012645Hac136c90D7F9F2"),
				To:       common.HexToAddress("0x1234567890123456789012345678901234567890"),
				Value:    big.NewInt(2000000),
				Contract: contractAddr,
			},
			want: false,
		},
		{
			name: "below minimum value",
			event: &ERC20TransferEvent{
				From:     common.HexToAddress("0x8ba1f109551bD432803012645Hac136c90D7F9F2"),
				To:       watchedAddr,
				Value:    big.NewInt(500000), // 0.5 USDT
				Contract: contractAddr,
			},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := filter.IsRelevantTransfer(tt.event); got != tt.want {
				t.Errorf("IsRelevantTransfer() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestEventFilter_GetTransferDirection(t *testing.T) {
	filter := NewEventFilter()
	addr1 := common.HexToAddress("0x742d35Cc6bf426C3b5F8E8A8E19B142e2b96C4df")
	addr2 := common.HexToAddress("0x8ba1f109551bD432803012645Hac136c90D7F9F2")
	externalAddr := common.HexToAddress("0x1234567890123456789012345678901234567890")

	filter.AddWatchedAddress(addr1)
	filter.AddWatchedAddress(addr2)

	tests := []struct {
		name  string
		event *ERC20TransferEvent
		want  TransferDirection
	}{
		{
			name: "incoming transfer",
			event: &ERC20TransferEvent{
				From: externalAddr,
				To:   addr1,
			},
			want: DirectionIncoming,
		},
		{
			name: "outgoing transfer",
			event: &ERC20TransferEvent{
				From: addr1,
				To:   externalAddr,
			},
			want: DirectionOutgoing,
		},
		{
			name: "internal transfer",
			event: &ERC20TransferEvent{
				From: addr1,
				To:   addr2,
			},
			want: DirectionInternal,
		},
		{
			name: "ignored transfer",
			event: &ERC20TransferEvent{
				From: externalAddr,
				To:   common.HexToAddress("0x9999999999999999999999999999999999999999"),
			},
			want: DirectionIgnored,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := filter.GetTransferDirection(tt.event); got != tt.want {
				t.Errorf("GetTransferDirection() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFormatTransferEvent(t *testing.T) {
	event := &ERC20TransferEvent{
		From:        common.HexToAddress("0x742d35Cc6bf426C3b5F8E8A8E19B142e2b96C4df"),
		To:          common.HexToAddress("0x8ba1f109551bD432803012645Hac136c90D7F9F2"),
		Value:       big.NewInt(100500000), // 100.5 USDT
		TxHash:      common.HexToHash("0x1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef"),
		BlockNumber: 18500000,
	}

	formatted := FormatTransferEvent(event, 6) // USDT decimals

	// Check that the formatted string contains expected elements
	expectedElements := []string{
		"Transfer:",
		"0x742d35cc", // from address (truncated)
		"100.5",      // formatted value
		"Block: 18500000",
		"0x12345678", // tx hash (truncated)
	}

	for _, element := range expectedElements {
		if !contains(formatted, element) {
			t.Errorf("Formatted string should contain %q, got: %s", element, formatted)
		}
	}
}

func TestValidateERC20Address(t *testing.T) {
	tests := []struct {
		name    string
		addr    common.Address
		wantErr bool
	}{
		{
			name:    "valid address",
			addr:    common.HexToAddress("0xdAC17F958D2ee523a2206206994597C13D831ec7"),
			wantErr: false,
		},
		{
			name:    "zero address",
			addr:    common.Address{},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateERC20Address(tt.addr)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateERC20Address() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestParseHexToAddress(t *testing.T) {
	tests := []struct {
		name    string
		hexStr  string
		want    common.Address
		wantErr bool
	}{
		{
			name:    "valid address",
			hexStr:  "0xdAC17F958D2ee523a2206206994597C13D831ec7",
			want:    common.HexToAddress("0xdAC17F958D2ee523a2206206994597C13D831ec7"),
			wantErr: false,
		},
		{
			name:    "no 0x prefix",
			hexStr:  "dAC17F958D2ee523a2206206994597C13D831ec7",
			wantErr: true,
		},
		{
			name:    "too short",
			hexStr:  "0xdAC17F958D2ee523a2206206994597C13D831ec",
			wantErr: true,
		},
		{
			name:    "too long",
			hexStr:  "0xdAC17F958D2ee523a2206206994597C13D831ec7123",
			wantErr: true,
		},
		{
			name:    "invalid hex",
			hexStr:  "0xdAC17F958D2ee523a2206206994597C13D831ecG",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseHexToAddress(tt.hexStr)
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseHexToAddress() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && got != tt.want {
				t.Errorf("ParseHexToAddress() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCreateTransferTopics(t *testing.T) {
	fromAddr := common.HexToAddress("0x742d35Cc6bf426C3b5F8E8A8E19B142e2b96C4df")
	toAddr := common.HexToAddress("0x8ba1f109551bD432803012645Hac136c90D7F9F2")

	tests := []struct {
		name     string
		fromAddr *common.Address
		toAddr   *common.Address
		wantLen  int
	}{
		{
			name:     "both addresses",
			fromAddr: &fromAddr,
			toAddr:   &toAddr,
			wantLen:  3,
		},
		{
			name:     "only from address",
			fromAddr: &fromAddr,
			toAddr:   nil,
			wantLen:  3,
		},
		{
			name:     "only to address",
			fromAddr: nil,
			toAddr:   &toAddr,
			wantLen:  3,
		},
		{
			name:     "no addresses",
			fromAddr: nil,
			toAddr:   nil,
			wantLen:  3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			topics := CreateTransferTopics(tt.fromAddr, tt.toAddr)
			if len(topics) != tt.wantLen {
				t.Errorf("CreateTransferTopics() length = %v, want %v", len(topics), tt.wantLen)
			}

			// First topic should always be Transfer signature
			if len(topics[0]) != 1 || topics[0][0] != TransferEventSignature {
				t.Error("First topic should be Transfer event signature")
			}
		})
	}
}

// Helper function to check if a string contains a substring
func contains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}