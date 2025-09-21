#!/bin/bash
# Development Seed Script
# Loads development data (USDT + USDC + test addresses)

echo "🌱 Loading development seed data..."

# Check if container is running
if ! docker ps | grep -q indexer-postgres; then
    echo "❌ PostgreSQL container not running. Start with: docker-compose up -d postgres"
    exit 1
fi

# Load development seed data
echo "📊 Loading chains and currencies (USDT + USDC)..."
docker exec indexer-postgres psql -U indexer -d usdt_indexer -f /docker-entrypoint-initdb.d/../seed/development/01_chains_and_currencies.sql

echo "🏠 Loading test addresses..."
docker exec indexer-postgres psql -U indexer -d usdt_indexer -f /docker-entrypoint-initdb.d/../seed/development/02_test_addresses.sql

echo "✅ Development seed data loaded successfully!"
echo ""
echo "📋 Summary:"
docker exec indexer-postgres psql -U indexer -d usdt_indexer -c "SELECT COUNT(*) as chains FROM chains;"
docker exec indexer-postgres psql -U indexer -d usdt_indexer -c "SELECT COUNT(*) as currencies FROM currencies;"
docker exec indexer-postgres psql -U indexer -d usdt_indexer -c "SELECT COUNT(*) as addresses FROM watched_addresses;"