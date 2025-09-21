-- Payment Gateway Database Schema (EVM-focused, Tron-ready)
-- Designed for incoming payment detection and processing

-- Enable extension for UUID generation
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Enum for chain types (extensible for future blockchains)
CREATE TYPE chain_type AS ENUM ('EVM', 'TRON');

-- Enum for transaction status
CREATE TYPE transaction_status AS ENUM ('pending', 'confirmed', 'failed');

-- Table: chains
-- Stores supported blockchain networks
CREATE TABLE chains (
    id SERIAL PRIMARY KEY,
    name VARCHAR(50) NOT NULL UNIQUE,        -- ethereum, bsc, polygon, arbitrum
    chain_id INTEGER,                        -- 1, 56, 137, 42161 (NULL for non-EVM)
    chain_type chain_type NOT NULL,          -- EVM or TRON
    block_time INTEGER DEFAULT 12,           -- Average block time in seconds
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Table: currencies
-- Supports multiple tokens (USDT, USDC, DAI, etc.) across chains
CREATE TABLE currencies (
    id SERIAL PRIMARY KEY,
    chain_id INTEGER NOT NULL REFERENCES chains(id),
    contract_address VARCHAR(50) NOT NULL,   -- 0x... for EVM, T... for Tron
    symbol VARCHAR(10) NOT NULL,             -- USDT, USDC, DAI
    name VARCHAR(100) NOT NULL,              -- Tether USD, USD Coin
    decimals INTEGER NOT NULL,               -- 6 for USDT, 18 for most others
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(chain_id, contract_address)
);

-- Table: watched_addresses
-- Payment gateway deposit addresses (incoming payments only)
CREATE TABLE watched_addresses (
    id SERIAL PRIMARY KEY,
    address VARCHAR(50) NOT NULL,            -- 0x... for EVM, T... for Tron
    chain_type chain_type NOT NULL,          -- Which blockchain type
    customer_id VARCHAR(100),                -- Optional customer/order reference
    label VARCHAR(100),                      -- Human-readable label
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(address, chain_type)              -- Same address can exist on different chain types
);

-- Table: processed_blocks
-- Tracks processed blocks to avoid reprocessing
CREATE TABLE processed_blocks (
    id SERIAL PRIMARY KEY,
    chain_id INTEGER NOT NULL REFERENCES chains(id),
    block_number BIGINT NOT NULL,
    block_hash VARCHAR(66) NOT NULL,
    timestamp TIMESTAMP NOT NULL,
    payments_found INTEGER DEFAULT 0,        -- Number of incoming payments in this block
    processed_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(chain_id, block_number)
);

-- Table: payments
-- INCOMING payments to watched addresses (payment gateway focus)
CREATE TABLE payments (
    id UUID DEFAULT uuid_generate_v4() PRIMARY KEY,
    chain_id INTEGER NOT NULL REFERENCES chains(id),
    currency_id INTEGER NOT NULL REFERENCES currencies(id),

    -- Blockchain transaction data
    block_number BIGINT NOT NULL,
    transaction_hash VARCHAR(66) NOT NULL,
    log_index INTEGER NOT NULL,

    -- Payment details
    from_address VARCHAR(50) NOT NULL,       -- Customer/sender
    to_address VARCHAR(50) NOT NULL,         -- Our deposit address (always watched)
    amount NUMERIC(78, 0) NOT NULL,          -- Raw amount (depends on token decimals)
    amount_formatted DECIMAL(32, 18) NOT NULL, -- Human readable amount

    -- Payment gateway fields
    deposit_address_id INTEGER NOT NULL REFERENCES watched_addresses(id),
    customer_reference VARCHAR(100),         -- Optional order ID/customer ID

    -- Status tracking
    timestamp TIMESTAMP NOT NULL,
    status transaction_status DEFAULT 'pending',
    confirmations INTEGER DEFAULT 0,

    -- Metadata
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    confirmed_at TIMESTAMP,                  -- When status became 'confirmed'

    UNIQUE(chain_id, transaction_hash, log_index)
);

-- Performance indexes for payment gateway queries
CREATE INDEX idx_payments_deposit_address ON payments(deposit_address_id);
CREATE INDEX idx_payments_status ON payments(status);
CREATE INDEX idx_payments_timestamp ON payments(timestamp);
CREATE INDEX idx_payments_customer_ref ON payments(customer_reference) WHERE customer_reference IS NOT NULL;
CREATE INDEX idx_payments_chain_currency ON payments(chain_id, currency_id);
CREATE INDEX idx_payments_confirmations ON payments(confirmations);
CREATE INDEX idx_payments_pending ON payments(status, timestamp) WHERE status = 'pending';

CREATE INDEX idx_processed_blocks_chain_block ON processed_blocks(chain_id, block_number);
CREATE INDEX idx_watched_addresses_active ON watched_addresses(chain_type, is_active) WHERE is_active = true;
CREATE INDEX idx_currencies_active ON currencies(chain_id, is_active) WHERE is_active = true;

-- Payment gateway specific views
CREATE VIEW pending_payments AS
SELECT
    p.*,
    w.address as deposit_address,
    w.label as wallet_label,
    w.customer_id,
    c.symbol as token_symbol,
    c.decimals as token_decimals,
    ch.name as chain_name,
    ch.chain_type
FROM payments p
JOIN watched_addresses w ON p.deposit_address_id = w.id
JOIN currencies c ON p.currency_id = c.id
JOIN chains ch ON p.chain_id = ch.id
WHERE p.status = 'pending'
ORDER BY p.timestamp DESC;

CREATE VIEW confirmed_payments AS
SELECT
    p.*,
    w.address as deposit_address,
    w.label as wallet_label,
    w.customer_id,
    c.symbol as token_symbol,
    c.decimals as token_decimals,
    ch.name as chain_name,
    ch.chain_type
FROM payments p
JOIN watched_addresses w ON p.deposit_address_id = w.id
JOIN currencies c ON p.currency_id = c.id
JOIN chains ch ON p.chain_id = ch.id
WHERE p.status = 'confirmed'
ORDER BY p.confirmed_at DESC;

-- Function to get watched addresses for a specific chain type
CREATE OR REPLACE FUNCTION get_watched_addresses_by_chain_type(ct chain_type)
RETURNS TABLE(address VARCHAR(50), customer_id VARCHAR(100)) AS $$
BEGIN
    RETURN QUERY
    SELECT w.address, w.customer_id
    FROM watched_addresses w
    WHERE w.chain_type = ct AND w.is_active = true;
END;
$$ LANGUAGE plpgsql;

-- Function to check if address is watched
CREATE OR REPLACE FUNCTION is_watched_address(addr VARCHAR(50), ct chain_type)
RETURNS BOOLEAN AS $$
BEGIN
    RETURN EXISTS (
        SELECT 1 FROM watched_addresses
        WHERE address = addr AND chain_type = ct AND is_active = true
    );
END;
$$ LANGUAGE plpgsql;