-- Development Seed Data: Test Watched Addresses
-- Test deposit addresses for development and testing only with UPSERT support

-- Insert test deposit addresses for development
INSERT INTO watched_addresses (address, chain_type, customer_id, label) VALUES
-- Test EVM addresses for development
('0x742d35Cc6634C0532925a3b8D1FCf2fF6e40EFC7', 'EVM', 'DEV_CUST001', 'Dev Customer 1 Deposit'),
('0x28C6c06298d514Db089934071355E5743bf21d60', 'EVM', 'DEV_CUST002', 'Dev Customer 2 Deposit'),
('0xDFd5293D8e347dFe59E90eFd55b2956a1343963d', 'EVM', 'DEV_ORDER123', 'Dev Order #123 Payment'),
('0x1234567890123456789012345678901234567890', 'EVM', 'DEV_TEST001', 'Development Test Address')
ON CONFLICT (address, chain_type) DO UPDATE SET
    customer_id = EXCLUDED.customer_id,
    label = EXCLUDED.label;

-- Note: Production addresses are generated dynamically by the payment gateway
-- and should never be seeded in the database