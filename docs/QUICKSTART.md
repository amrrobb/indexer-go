# Quick Start Guide

Complete guide to get the Multi-Chain Payment Gateway running in minutes.

## 🚀 NPM-like Development Experience

This project uses **Taskfile** to provide npm-like commands similar to `pnpm run dev`. All commands use the `task` command instead of `go run`.

### Install Task Runner
```bash
# Install task (Go-based task runner)
go install github.com/go-task/task/v3/cmd/task@latest

# Verify installation
task --version
```

## ⚡ Quick Setup (One Command)

```bash
# Complete development setup
task setup
```

This will:
- Download dependencies
- Start PostgreSQL database
- Start ERPC instance
- Run database migrations
- Show next steps

## 🎯 Common Development Commands

### Development
```bash
# Start gateway (like pnpm run dev)
task dev

# Start legacy indexer for testing
task dev-indexer

# Run complete test suite
task full-test
```

### Infrastructure
```bash
# Start all infrastructure (DB + ERPC)
task infra-up

# Stop all infrastructure
task infra-down

# Reset database completely
task db-reset
```

### Testing
```bash
# Run all tests
task test

# Test specific components
task test-erpc          # Test ERPC connectivity
task test-websocket     # Test WebSocket resilience
task test-dynamic       # Test complete architecture
task test-api          # Test API server
```

### Building
```bash
# Build gateway binary
task build

# Build all binaries
task build-all

# Clean build artifacts
task clean
```

### API Testing
```bash
# Test API health (no auth required)
task api-health

# Get worker statistics
task api-stats

# Get chain status
task api-chains
```

## 📋 Manual Setup (Step by Step)

If you prefer manual control:

### 1. Install Dependencies
```bash
task deps
```

### 2. Start Infrastructure
```bash
# Start PostgreSQL
task db-up

# Start ERPC
task erpc-up
```

### 3. Setup Database
```bash
# Run migrations
task db-migrate
```

### 4. Run the Gateway
```bash
# Start in development mode
task dev
```

## 🗄️ Database Management

### Quick Database Operations
```bash
# Start database
task db-up

# Stop database
task db-down

# Run migrations
task db-migrate

# Complete reset (WARNING: Deletes all data)
task db-reset
```

### Manual Database Access
```bash
# Load environment variables
source .env

# Connect to database
psql "$DATABASE_URL"

# Run specific SQL file
psql "$DATABASE_URL" -f database/init/01_schema.sql
```

## 🔗 ERPC Management

### ERPC Operations
```bash
# Start ERPC
task erpc-up

# Stop ERPC
task erpc-down

# View ERPC logs
task erpc-logs

# Test ERPC connectivity
task test-erpc
```

### Manual ERPC Testing
```bash
# Test Ethereum via ERPC
curl -X POST 'http://localhost:9000/main/evm/1' \
--header 'Content-Type: application/json' \
--data '{"method": "eth_chainId", "params": [], "id": 1, "jsonrpc": "2.0"}'

# Test Polygon via ERPC
curl -X POST 'http://localhost:9000/main/evm/137' \
--header 'Content-Type: application/json' \
--data '{"method": "eth_chainId", "params": [], "id": 1, "jsonrpc": "2.0"}'
```

## 🌐 API Testing

### Health Check (No Authentication)
```bash
curl http://localhost:8080/api/v1/health
```

### Authenticated Endpoints

The API key is automatically loaded from your `.env` file when using task commands:

```bash
# Worker statistics (uses API_KEY from .env)
task api-stats

# Chain status (uses API_KEY from .env)
task api-chains
```

**Manual curl commands (if needed):**
```bash
# Load environment variables first
source .env

# Worker statistics
curl -H "Authorization: Bearer $API_KEY" \
  http://localhost:8080/api/v1/workers/stats

# Chain status
curl -H "Authorization: Bearer $API_KEY" \
  http://localhost:8080/api/v1/chains

# Enable Ethereum chain
curl -X POST -H "Authorization: Bearer $API_KEY" \
  http://localhost:8080/api/v1/workers/ethereum/enable

# Disable Ethereum chain
curl -X POST -H "Authorization: Bearer $API_KEY" \
  http://localhost:8080/api/v1/workers/ethereum/disable
```

## 🐳 Docker Support

### Using Docker Compose
```bash
# Start full stack
task docker-up

# Stop all services
task docker-down

# View logs
task docker-logs

# Build custom image
task docker-build
```

### Manual Docker Commands
```bash
# Start only database
docker-compose up -d postgres

# Start only ERPC
docker-compose up -d erpc

# View specific service logs
docker-compose logs -f postgres
docker-compose logs -f erpc
```

## 🔧 Development Workflow

### Daily Development
```bash
# 1. Start infrastructure
task infra-up

# 2. Start gateway
task dev

# 3. In another terminal, test changes
task test

# 4. Build when ready
task build
```

### Clean Development Environment
```bash
# Clean everything and start fresh
task infra-down
task clean
task setup
task dev
```

## 📊 Monitoring & Statistics

### Real-time Monitoring
```bash
# Gateway logs (console output from task dev)
# Shows real-time blockchain processing

# API statistics
task api-stats

# Chain-specific statistics
curl -H "Authorization: Bearer $API_KEY" \
  http://localhost:8080/api/v1/workers/ethereum/stats
```

### Performance Testing
```bash
# Run complete architecture test
task test-dynamic

# Test WebSocket resilience
task test-websocket

# Load test API endpoints
go run examples/test-api-load/main.go
```

## 🚨 Troubleshooting

### Common Issues

#### Database Connection Failed
```bash
# Check database status
task db-up
docker-compose ps postgres

# Reset database
task db-reset
```

#### ERPC Connection Failed
```bash
# Check ERPC status
task erpc-up
docker-compose ps erpc

# Test connectivity
task test-erpc
```

#### Port Already in Use
```bash
# Check what's using port 8080
lsof -i :8080

# Stop the gateway
# Press Ctrl+C in the terminal running task dev
```

#### API Authentication Failed
```bash
# Verify API key in .env file
cat .env | grep API_KEY

# Test with task command (automatically uses .env)
task api-stats

# Or load environment and test manually
source .env
curl -H "Authorization: Bearer $API_KEY" \
  http://localhost:8080/api/v1/workers/stats
```

### Getting Help
```bash
# List all available tasks
task help
task --list

# Show task details
task --summary dev
```

## 🎯 Production Deployment

### Build for Production
```bash
# Build optimized binary
task build

# Test the binary
./bin/gateway

# Build Docker image
task docker-build
```

### Environment Configuration
```bash
# Copy example environment
cp .env.example .env

# Edit for production
vim .env
```

## 📖 Next Steps

1. **Learn the API**: Check [API.md](./API.md) for complete endpoint documentation
2. **Understand WebSockets**: Read [WEBSOCKET.md](./WEBSOCKET.md) for resilience details
3. **Configure Confirmations**: See [CONFIRMATIONS.md](./CONFIRMATIONS.md) for security settings
4. **Deploy to Production**: Follow [DEPLOYMENT.md](./DEPLOYMENT.md) for deployment guide

## 🔗 Quick Links

- **Main README**: [README.md](./README.md) - Complete project overview
- **API Reference**: [API.md](./API.md) - All endpoints and examples
- **WebSocket Guide**: [WEBSOCKET.md](./WEBSOCKET.md) - Multi-provider resilience
- **Confirmation System**: [CONFIRMATIONS.md](./CONFIRMATIONS.md) - CEX-style security
- **Deployment Guide**: [DEPLOYMENT.md](./DEPLOYMENT.md) - Production deployment

---

**You now have npm-like development experience with Go!** 🚀

Use `task dev` instead of `pnpm run dev` and enjoy the same smooth developer experience.