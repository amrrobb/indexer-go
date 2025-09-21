-- Production Seed Data: Mainnet Chains and USDT Only
-- Only USDT currency for real payment processing with UPSERT support

-- Insert supported EVM mainnet chains only
INSERT INTO chains (name, chain_id, chain_type, block_time) VALUES
('ethereum', 1, 'EVM', 12),
('bsc', 56, 'EVM', 3),
('polygon', 137, 'EVM', 2),
('arbitrum', 42161, 'EVM', 1)
ON CONFLICT (name) DO UPDATE SET
    chain_id = EXCLUDED.chain_id,
    chain_type = EXCLUDED.chain_type,
    block_time = EXCLUDED.block_time;

-- Insert USDT only (production payment gateway)
INSERT INTO currencies (chain_id, contract_address, symbol, name, decimals) VALUES
-- Ethereum USDT (6 decimals)
(1, '0xdAC17F958D2ee523a2206206994597C13D831ec7', 'USDT', 'Tether USD', 6),
-- BSC USDT (18 decimals)
(2, '0x55d398326f99059fF775485246999027B3197955', 'USDT', 'Tether USD', 18),
-- Polygon USDT (6 decimals)
(3, '0xc2132D05D31c914a87C6611C10748AEb04B58e8F', 'USDT', 'Tether USD', 6),
-- Arbitrum USDT (6 decimals)
(4, '0xdAC17F958D2ee523a2206206994597C13D831ec7', 'USDT', 'Tether USD', 6)
ON CONFLICT (chain_id, contract_address) DO UPDATE SET
    symbol = EXCLUDED.symbol,
    name = EXCLUDED.name,
    decimals = EXCLUDED.decimals;