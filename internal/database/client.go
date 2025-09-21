// Package database provides database connectivity and operations
// This demonstrates Go database patterns with sqlx
package database

import (
	"context"
	"fmt"
	"time"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq" // PostgreSQL driver
)

// Client wraps sqlx.DB and provides high-level database operations
// This follows the Repository pattern for clean database abstraction
type Client struct {
	db *sqlx.DB
}

// NewClient creates a new database client with connection pooling
// This demonstrates Go's constructor pattern and connection management
func NewClient(databaseURL string) (*Client, error) {
	// Connect to PostgreSQL with sqlx (enhanced database/sql)
	db, err := sqlx.Connect("postgres", databaseURL)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	// Configure connection pool for production use
	db.SetMaxOpenConns(25)                 // Maximum number of open connections
	db.SetMaxIdleConns(5)                  // Maximum number of idle connections
	db.SetConnMaxLifetime(5 * time.Minute) // Maximum connection lifetime

	// Test the connection
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return &Client{db: db}, nil
}

// Close closes the database connection
// Always call this in your main function with defer
func (c *Client) Close() error {
	return c.db.Close()
}

// Health checks if the database connection is healthy
// Useful for health check endpoints in your API
func (c *Client) Health(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	return c.db.PingContext(ctx)
}

// CHAIN OPERATIONS
// ================

// GetChains returns all active blockchain networks
func (c *Client) GetChains(ctx context.Context) ([]Chain, error) {
	var chains []Chain
	query := `SELECT id, name, chain_id, chain_type, block_time, is_active, created_at
			  FROM chains
			  WHERE is_active = true
			  ORDER BY name`

	err := c.db.SelectContext(ctx, &chains, query)
	if err != nil {
		return nil, fmt.Errorf("failed to get chains: %w", err)
	}

	return chains, nil
}

// GetChainByName returns a specific chain by name (e.g., "ethereum")
func (c *Client) GetChainByName(ctx context.Context, name string) (*Chain, error) {
	var chain Chain
	query := `SELECT id, name, chain_id, chain_type, block_time, is_active, created_at
			  FROM chains
			  WHERE name = $1 AND is_active = true`

	err := c.db.GetContext(ctx, &chain, query, name)
	if err != nil {
		return nil, fmt.Errorf("failed to get chain %s: %w", name, err)
	}

	return &chain, nil
}

// CURRENCY OPERATIONS
// ===================

// GetCurrenciesByChain returns all active currencies for a specific chain
func (c *Client) GetCurrenciesByChain(ctx context.Context, chainID int) ([]Currency, error) {
	var currencies []Currency
	query := `SELECT id, chain_id, contract_address, symbol, name, decimals, is_active, created_at
			  FROM currencies
			  WHERE chain_id = $1 AND is_active = true
			  ORDER BY symbol`

	err := c.db.SelectContext(ctx, &currencies, query, chainID)
	if err != nil {
		return nil, fmt.Errorf("failed to get currencies for chain %d: %w", chainID, err)
	}

	return currencies, nil
}

// GetCurrencyByContract returns a currency by its contract address and chain
func (c *Client) GetCurrencyByContract(ctx context.Context, chainID int, contractAddress string) (*Currency, error) {
	var currency Currency
	query := `SELECT id, chain_id, contract_address, symbol, name, decimals, is_active, created_at
			  FROM currencies
			  WHERE chain_id = $1 AND contract_address = $2 AND is_active = true`

	err := c.db.GetContext(ctx, &currency, query, chainID, contractAddress)
	if err != nil {
		return nil, fmt.Errorf("failed to get currency %s on chain %d: %w", contractAddress, chainID, err)
	}

	return &currency, nil
}

// WATCHED ADDRESS OPERATIONS
// ===========================

// GetWatchedAddresses returns all active watched addresses for a chain type
func (c *Client) GetWatchedAddresses(ctx context.Context, chainType string) ([]WatchedAddress, error) {
	var addresses []WatchedAddress
	query := `SELECT id, address, chain_type, customer_id, label, is_active, created_at
			  FROM watched_addresses
			  WHERE chain_type = $1 AND is_active = true
			  ORDER BY created_at`

	err := c.db.SelectContext(ctx, &addresses, query, chainType)
	if err != nil {
		return nil, fmt.Errorf("failed to get watched addresses for %s: %w", chainType, err)
	}

	return addresses, nil
}

// IsWatchedAddress checks if an address is being monitored
func (c *Client) IsWatchedAddress(ctx context.Context, address, chainType string) (bool, error) {
	var count int
	query := `SELECT COUNT(*) FROM watched_addresses
			  WHERE address = $1 AND chain_type = $2 AND is_active = true`

	err := c.db.GetContext(ctx, &count, query, address, chainType)
	if err != nil {
		return false, fmt.Errorf("failed to check if address is watched: %w", err)
	}

	return count > 0, nil
}

// AddWatchedAddress adds a new address to monitor
func (c *Client) AddWatchedAddress(ctx context.Context, addr WatchedAddress) (*WatchedAddress, error) {
	query := `INSERT INTO watched_addresses (address, chain_type, customer_id, label)
			  VALUES ($1, $2, $3, $4)
			  RETURNING id, address, chain_type, customer_id, label, is_active, created_at`

	var result WatchedAddress
	err := c.db.GetContext(ctx, &result, query, addr.Address, addr.ChainType, addr.CustomerID, addr.Label)
	if err != nil {
		return nil, fmt.Errorf("failed to add watched address: %w", err)
	}

	return &result, nil
}

// BLOCK PROCESSING OPERATIONS
// ============================

// GetLastProcessedBlock returns the highest block number processed for a chain
func (c *Client) GetLastProcessedBlock(ctx context.Context, chainID int) (int64, error) {
	var blockNumber int64
	query := `SELECT COALESCE(MAX(block_number), 0) FROM processed_blocks WHERE chain_id = $1`

	err := c.db.GetContext(ctx, &blockNumber, query, chainID)
	if err != nil {
		return 0, fmt.Errorf("failed to get last processed block for chain %d: %w", chainID, err)
	}

	return blockNumber, nil
}

// MarkBlockProcessed records that a block has been processed
func (c *Client) MarkBlockProcessed(ctx context.Context, block ProcessedBlock) error {
	query := `INSERT INTO processed_blocks (chain_id, block_number, block_hash, timestamp, payments_found)
			  VALUES ($1, $2, $3, $4, $5)
			  ON CONFLICT (chain_id, block_number) DO UPDATE SET
			  block_hash = EXCLUDED.block_hash,
			  payments_found = EXCLUDED.payments_found,
			  processed_at = CURRENT_TIMESTAMP`

	_, err := c.db.ExecContext(ctx, query, block.ChainID, block.BlockNumber, block.BlockHash, block.Timestamp, block.PaymentsFound)
	if err != nil {
		return fmt.Errorf("failed to mark block as processed: %w", err)
	}

	return nil
}

// PAYMENT OPERATIONS (Coming next...)
// ====================================

// GetPendingPayments returns all payments with pending status
func (c *Client) GetPendingPayments(ctx context.Context) ([]PaymentWithDetails, error) {
	var payments []PaymentWithDetails
	query := `SELECT p.*,
					 c.name as chain_name, c.chain_type,
					 curr.symbol as token_symbol, curr.name as token_name, curr.decimals as token_decimals,
					 w.label as wallet_label, w.customer_id
			  FROM payments p
			  JOIN chains c ON p.chain_id = c.id
			  JOIN currencies curr ON p.currency_id = curr.id
			  JOIN watched_addresses w ON p.deposit_address_id = w.id
			  WHERE p.status = 'pending'
			  ORDER BY p.timestamp DESC`

	err := c.db.SelectContext(ctx, &payments, query)
	if err != nil {
		return nil, fmt.Errorf("failed to get pending payments: %w", err)
	}

	return payments, nil
}

// StorePayment saves a new payment to the database
// This will be used by our indexer to store detected payments
func (c *Client) StorePayment(ctx context.Context, payment Payment) error {
	query := `INSERT INTO payments (
				chain_id, currency_id, block_number, transaction_hash, log_index,
				from_address, to_address, amount, amount_formatted,
				deposit_address_id, customer_reference, timestamp, status, confirmations
			  ) VALUES (
				$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14
			  ) ON CONFLICT (chain_id, transaction_hash, log_index) DO NOTHING`

	_, err := c.db.ExecContext(ctx, query,
		payment.ChainID, payment.CurrencyID, payment.BlockNumber,
		payment.TransactionHash, payment.LogIndex, payment.FromAddress,
		payment.ToAddress, payment.Amount, payment.AmountFormatted,
		payment.DepositAddressID, payment.CustomerReference,
		payment.Timestamp, payment.Status, payment.Confirmations)

	if err != nil {
		return fmt.Errorf("failed to store payment: %w", err)
	}

	return nil
}