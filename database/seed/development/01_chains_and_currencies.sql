-- Development Seed Data: Chains (Mainnet + Testnet), USDT + USDC for Testing
-- Multiple currencies for development and testing with UPSERT support

-- Insert supported EVM chains (mainnet + testnet for development)
INSERT INTO chains (name, chain_id, chain_type, block_time) VALUES
('ethereum', 1, 'EVM', 12),
('sepolia', 11155111, 'EVM', 12),
('bsc', 56, 'EVM', 3),
('polygon', 137, 'EVM', 2),
('arbitrum', 42161, 'EVM', 1),
('arbitrum_sepolia', 421614, 'EVM', 1)
ON CONFLICT (name) DO UPDATE SET
    chain_id = EXCLUDED.chain_id,
    chain_type = EXCLUDED.chain_type,
    block_time = EXCLUDED.block_time;

-- Insert USDT (primary) and USDC (testing) currencies
-- Use subqueries to reference chains by name instead of hardcoded IDs
INSERT INTO currencies (chain_id, contract_address, symbol, name, decimals) VALUES
-- Ethereum Mainnet
((SELECT id FROM chains WHERE name = 'ethereum'), '0xdAC17F958D2ee523a2206206994597C13D831ec7', 'USDT', 'Tether USD', 6),
((SELECT id FROM chains WHERE name = 'ethereum'), '0xA0b86a33E6410fB83Be7DD2A6C5e4db9e0e4e5F5', 'USDC', 'USD Coin', 6),
-- Sepolia Testnet (test tokens)
((SELECT id FROM chains WHERE name = 'sepolia'), '0x7169D38820dfd117C3FA1f22a697dBA58d90BA06', 'USDT', 'Test Tether USD', 6),
((SELECT id FROM chains WHERE name = 'sepolia'), '0x1c7D4B196Cb0C7B01d743Fbc6116a902379C7238', 'USDC', 'Test USD Coin', 6),
-- BSC Mainnet
((SELECT id FROM chains WHERE name = 'bsc'), '0x55d398326f99059fF775485246999027B3197955', 'USDT', 'Tether USD', 18),
((SELECT id FROM chains WHERE name = 'bsc'), '0x8AC76a51cc950d9822D68b83fE1Ad97B32Cd580d', 'USDC', 'USD Coin', 18),
-- Polygon Mainnet
((SELECT id FROM chains WHERE name = 'polygon'), '0xc2132D05D31c914a87C6611C10748AEb04B58e8F', 'USDT', 'Tether USD', 6),
((SELECT id FROM chains WHERE name = 'polygon'), '0x2791Bca1f2de4661ED88A30C99A7a9449Aa84174', 'USDC', 'USD Coin', 6),
-- Arbitrum Mainnet
((SELECT id FROM chains WHERE name = 'arbitrum'), '0xdAC17F958D2ee523a2206206994597C13D831ec7', 'USDT', 'Tether USD', 6),
((SELECT id FROM chains WHERE name = 'arbitrum'), '0xFF970A61A04b1cA14834A43f5dE4533eBDDB5CC8', 'USDC', 'USD Coin', 6),
-- Arbitrum Sepolia Testnet (test tokens)
((SELECT id FROM chains WHERE name = 'arbitrum_sepolia'), '0xf4423F4152966eBb106261740da907662A3569C5', 'USDT', 'Test Tether USD', 6),
((SELECT id FROM chains WHERE name = 'arbitrum_sepolia'), '0x75faf114eafb1BDbe2F0316DF893fd58CE46AA4d', 'USDC', 'Test USD Coin', 6)
ON CONFLICT (chain_id, contract_address) DO UPDATE SET
    symbol = EXCLUDED.symbol,
    name = EXCLUDED.name,
    decimals = EXCLUDED.decimals;