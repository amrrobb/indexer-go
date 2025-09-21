// Package database contains database models and operations for the payment gateway
// This demonstrates Go struct tags and database modeling
package database

import (
	"time"

	"github.com/google/uuid"
)

// Chain represents a blockchain network (Ethereum, BSC, Polygon, etc.)
type Chain struct {
	ID         int       `db:"id" json:"id"`
	Name       string    `db:"name" json:"name"`                 // ethereum, bsc, polygon
	ChainID    *int      `db:"chain_id" json:"chain_id"`         // 1, 56, 137 (NULL for non-EVM)
	ChainType  string    `db:"chain_type" json:"chain_type"`     // EVM, TRON
	BlockTime  int       `db:"block_time" json:"block_time"`     // Average block time in seconds
	IsActive   bool      `db:"is_active" json:"is_active"`
	CreatedAt  time.Time `db:"created_at" json:"created_at"`
}

// Currency represents a token/currency on a specific chain
type Currency struct {
	ID              int       `db:"id" json:"id"`
	ChainID         int       `db:"chain_id" json:"chain_id"`
	ContractAddress string    `db:"contract_address" json:"contract_address"` // Token contract
	Symbol          string    `db:"symbol" json:"symbol"`                     // USDT, USDC
	Name            string    `db:"name" json:"name"`                         // Tether USD
	Decimals        int       `db:"decimals" json:"decimals"`                 // 6 for USDT, 18 for most
	IsActive        bool      `db:"is_active" json:"is_active"`
	CreatedAt       time.Time `db:"created_at" json:"created_at"`
}

// WatchedAddress represents a deposit address we're monitoring for payments
type WatchedAddress struct {
	ID         int       `db:"id" json:"id"`
	Address    string    `db:"address" json:"address"`         // 0x... for EVM, T... for Tron
	ChainType  string    `db:"chain_type" json:"chain_type"`   // EVM, TRON
	CustomerID *string   `db:"customer_id" json:"customer_id"` // Optional customer/order reference
	Label      *string   `db:"label" json:"label"`             // Human-readable label
	IsActive   bool      `db:"is_active" json:"is_active"`
	CreatedAt  time.Time `db:"created_at" json:"created_at"`
}

// ProcessedBlock tracks which blocks have been processed to avoid reprocessing
type ProcessedBlock struct {
	ID            int       `db:"id" json:"id"`
	ChainID       int       `db:"chain_id" json:"chain_id"`
	BlockNumber   int64     `db:"block_number" json:"block_number"`
	BlockHash     string    `db:"block_hash" json:"block_hash"`
	Timestamp     time.Time `db:"timestamp" json:"timestamp"`
	PaymentsFound int       `db:"payments_found" json:"payments_found"` // Number of payments in this block
	ProcessedAt   time.Time `db:"processed_at" json:"processed_at"`
}

// Payment represents an incoming payment to a watched address
type Payment struct {
	ID                 uuid.UUID  `db:"id" json:"id"`
	ChainID            int        `db:"chain_id" json:"chain_id"`
	CurrencyID         int        `db:"currency_id" json:"currency_id"`
	BlockNumber        int64      `db:"block_number" json:"block_number"`
	TransactionHash    string     `db:"transaction_hash" json:"transaction_hash"`
	LogIndex           int        `db:"log_index" json:"log_index"`
	FromAddress        string     `db:"from_address" json:"from_address"`         // Customer/sender
	ToAddress          string     `db:"to_address" json:"to_address"`             // Our deposit address
	Amount             string     `db:"amount" json:"amount"`                     // Raw amount (string for big numbers)
	AmountFormatted    float64    `db:"amount_formatted" json:"amount_formatted"` // Human readable
	DepositAddressID   int        `db:"deposit_address_id" json:"deposit_address_id"`
	CustomerReference  *string    `db:"customer_reference" json:"customer_reference"`
	Timestamp          time.Time  `db:"timestamp" json:"timestamp"`
	Status             string     `db:"status" json:"status"`         // pending, confirmed, failed
	Confirmations      int        `db:"confirmations" json:"confirmations"`
	CreatedAt          time.Time  `db:"created_at" json:"created_at"`
	ConfirmedAt        *time.Time `db:"confirmed_at" json:"confirmed_at"`
}

// PaymentWithDetails represents a payment with joined chain, currency, and address info
// This is useful for API responses and display
type PaymentWithDetails struct {
	Payment
	ChainName    string `db:"chain_name" json:"chain_name"`
	ChainType    string `db:"chain_type" json:"chain_type"`
	TokenSymbol  string `db:"token_symbol" json:"token_symbol"`
	TokenName    string `db:"token_name" json:"token_name"`
	Decimals     int    `db:"token_decimals" json:"token_decimals"`
	WalletLabel  string `db:"wallet_label" json:"wallet_label"`
	CustomerID   string `db:"customer_id" json:"customer_id"`
}