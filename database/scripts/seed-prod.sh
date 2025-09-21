#!/bin/bash
# Production Seed Script
# Loads production data (USDT only, no test addresses)

echo "🏭 Loading production seed data..."

# Check if container is running
if ! docker ps | grep -q indexer-postgres; then
    echo "❌ PostgreSQL container not running."
    exit 1
fi

# Load production seed data
echo "📊 Loading chains and currencies (USDT only)..."
docker exec indexer-postgres psql -U indexer -d usdt_indexer -f /docker-entrypoint-initdb.d/../seed/production/01_chains_and_currencies.sql

echo "✅ Production seed data loaded successfully!"
echo ""
echo "📋 Summary:"
docker exec indexer-postgres psql -U indexer -d usdt_indexer -c "SELECT COUNT(*) as chains FROM chains;"
docker exec indexer-postgres psql -U indexer -d usdt_indexer -c "SELECT COUNT(*) as currencies FROM currencies;"
echo "Note: No test addresses loaded in production (addresses added dynamically)"