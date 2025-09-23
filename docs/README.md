# Dynamic Multi-Chain Payment Gateway

A production-ready Go-based blockchain payment gateway with real-time event processing, dynamic worker scaling, and enterprise-grade reliability.

## 🏗️ Architecture Overview

This system provides a complete payment gateway infrastructure supporting multiple EVM-compatible blockchains with automatic scaling, multi-provider failover, and CEX-style confirmation security.

### Key Features

- **Dynamic Worker Management**: Runtime scaling based on active chains
- **Multi-Provider WebSocket Resilience**: DRPC → Alchemy → Infura failover
- **Local ERPC Integration**: Optimal performance with automatic fallback
- **CEX-Style Confirmations**: Chain-specific security requirements
- **Real-time API**: REST endpoints for payment tracking and management
- **Production Ready**: Comprehensive error handling and monitoring

## 🚀 Quick Start

### Prerequisites

- Go 1.19+
- PostgreSQL 15+ (via Docker)
- Docker (for ERPC instance)
- API keys for WebSocket providers (DRPC, Alchemy, Infura)

### NPM-like Development Experience

This project uses **Taskfile** for npm-like commands. Install the task runner first:

```bash
# Install task runner (Go-based alternative to npm scripts)
go install github.com/go-task/task/v3/cmd/task@latest
```

### One-Command Setup

```bash
# Complete development setup (like npm install + setup)
task setup
```

### Start Development

```bash
# Start the gateway (like pnpm run dev)
task dev
```

### Alternative Manual Setup

1. **Clone and setup**
   ```bash
   git clone <repository-url>
   cd indexer-go
   cp .env.example .env
   # Edit .env with your configuration
   ```

2. **Start infrastructure and run**
   ```bash
   task infra-up    # Start PostgreSQL and ERPC
   task db-migrate  # Initialize database
   task dev         # Start the gateway
   ```

**📖 For detailed setup and all available commands, see [Quick Start Guide](./QUICKSTART.md)**

## ⚡ NPM-like Commands

| NPM/PNPM Command | Task Command | Description |
|------------------|--------------|-------------|
| `pnpm run dev` | `task dev` | Start development server |
| `pnpm run build` | `task build` | Build production binary |
| `pnpm run test` | `task test` | Run all tests |
| `pnpm install` | `task deps` | Download dependencies |
| `pnpm run clean` | `task clean` | Clean build artifacts |
| `docker-compose up` | `task infra-up` | Start infrastructure |

### Common Development Tasks
```bash
task dev           # Start gateway in development mode
task test          # Run all tests
task build         # Build production binary
task api-health    # Test API endpoints
task db-reset      # Reset database completely
task full-test     # Run complete test suite
```

## 📁 Project Structure

```
indexer-go/
├── cmd/
│   ├── gateway/           # Main application entry point
│   └── indexer/          # Legacy indexer (Phase 2)
├── internal/
│   ├── api/              # REST API server and endpoints
│   ├── blockchain/       # Blockchain clients and WebSocket management
│   ├── config/           # Configuration management
│   ├── confirmation/     # CEX-style confirmation system
│   ├── database/         # Database operations and models
│   ├── indexer/          # Dynamic worker management
│   └── payment/          # Payment detection and processing
├── examples/             # Test applications and demos
├── database/            # Database schema and migrations
├── docs/               # Documentation
└── .env               # Environment configuration
```

## 🔧 Configuration

### Environment Variables

| Variable | Description | Example |
|----------|-------------|---------|
| `DATABASE_URL` | PostgreSQL connection string | `postgresql://user:pass@localhost:5532/db` |
| `ERPC_BASE_URL` | Local ERPC instance URL | `http://localhost:9000` |
| `DRPC_API_KEY` | DRPC WebSocket API key | `your_drpc_key` |
| `ALCHEMY_API_KEY` | Alchemy WebSocket API key | `your_alchemy_key` |
| `INFURA_API_KEY` | Infura WebSocket API key | `your_infura_key` |
| `API_KEY` | Gateway API authentication | `secure_api_key_here` |

### Supported Chains

| Chain | Chain ID | WebSocket Support | ERPC URL |
|-------|----------|-------------------|----------|
| Ethereum | 1 | ✅ | `http://localhost:9000/main/evm/1` |
| Polygon | 137 | ✅ | `http://localhost:9000/main/evm/137` |
| BSC | 56 | ✅ | `http://localhost:9000/main/evm/56` |
| Arbitrum | 42161 | ✅ | `http://localhost:9000/main/evm/42161` |

## 🌐 API Reference

### Base URL
```
http://localhost:8080/api/v1
```

### Authentication
Include API key in headers:
```
Authorization: Bearer your_api_key_here
# OR
Authorization: ApiKey your_api_key_here
```

### Core Endpoints

#### Health Check
```http
GET /health
```
**Response:**
```json
{
  "status": "healthy",
  "timestamp": "2025-09-22T15:17:53Z",
  "uptime": "2h30m15s",
  "version": "1.0.0",
  "services": {
    "database": "healthy",
    "webhooks": "healthy"
  }
}
```

#### Worker Management
```http
GET /workers/stats
POST /workers/{chain_name}/enable
POST /workers/{chain_name}/disable
GET /workers/{chain_name}/stats
```

#### Chain Management
```http
GET /chains
GET /chains/{chain_name}/status
```

#### Payment Tracking
```http
GET /payments
GET /payments/{payment_id}
GET /payments/{payment_id}/confirmations
```

#### Confirmation System
```http
GET /confirmations/stats
```

## 🏭 Production Deployment

### Docker Deployment

1. **Build the image**
   ```bash
   docker build -t payment-gateway .
   ```

2. **Run with Docker Compose**
   ```bash
   docker-compose up -d
   ```

### Environment-Specific Configuration

#### Development
- Uses public RPC fallbacks
- Reduced confirmation requirements
- Debug logging enabled

#### Production
- Local ERPC for optimal performance
- Full confirmation requirements
- Comprehensive monitoring

### Monitoring

The gateway provides comprehensive metrics:

- **Worker Statistics**: Active workers, success rates
- **Connection Health**: WebSocket and HTTP status
- **Confirmation Progress**: Per-chain confirmation tracking
- **Performance Metrics**: Response times, throughput

## 🔒 Security

### Confirmation Requirements

| Chain | Confirmations | Rationale |
|-------|---------------|-----------|
| Ethereum | 12 | Standard security for high-value transactions |
| Polygon | 20 | Higher confirmation due to faster block times |
| BSC | 15 | Balanced security for BSC network |
| Arbitrum | 10 | L2 optimistic rollup security |

### API Security

- **Authentication**: Bearer token or API key
- **Rate Limiting**: Configurable per endpoint
- **Input Validation**: Comprehensive request validation
- **Error Handling**: Secure error messages without sensitive data

## 🧪 Testing

### Unit Tests
```bash
go test ./...
```

### Integration Tests
```bash
# Test local ERPC integration
go run examples/test-local-erpc/main.go

# Test WebSocket resilience
go run examples/test-websocket-resilience/main.go

# Test complete architecture
go run examples/test-dynamic-architecture/main.go

# Test confirmation system
go run examples/test-confirmation-system/main.go
```

### Load Testing
```bash
# Test API endpoints
go run examples/test-api-load/main.go
```

## 🔄 WebSocket Resilience

### Failover Chain

1. **DRPC WebSocket** (Primary)
   - `wss://eth.drpc.org/ogrpc?network=eth&dkey=API_KEY`

2. **Alchemy WebSocket** (Secondary)
   - `wss://eth-mainnet.g.alchemy.com/v2/API_KEY`

3. **Infura WebSocket** (Tertiary)
   - `wss://mainnet.infura.io/ws/v3/API_KEY`

4. **HTTP Polling Fallback**
   - Local ERPC: `http://localhost:9000/main/evm/1`
   - Public RPC: `https://eth.llamarpc.com`

### Automatic Recovery

- **Health Checks**: Every 30 seconds
- **Reconnection**: Exponential backoff (1s → 30s max)
- **Provider Switching**: Automatic failover on failure
- **Statistics Tracking**: Connection metrics and downtime

## 📊 Monitoring & Observability

### Key Metrics

- **Worker Health**: Active/inactive workers per chain
- **Connection Status**: WebSocket vs HTTP polling mode
- **Confirmation Progress**: Pending/confirmed payments
- **Performance**: Response times, block processing rate
- **Error Rates**: Connection failures, retry attempts

### Logging

Structured logging with levels:
- **INFO**: Normal operations, worker status changes
- **WARN**: Failover events, temporary connection issues
- **ERROR**: Critical failures, configuration problems
- **DEBUG**: Detailed WebSocket and HTTP operations

## 🆘 Troubleshooting

### Common Issues

#### ERPC Connection Failed
```
❌ Connection failed: Failed to get chain ID: 404 Not Found
```
**Solution**: Verify ERPC URL format and port:
```bash
curl -X POST 'http://localhost:9000/main/evm/1' \
--header 'Content-Type: application/json' \
--data '{"method": "eth_chainId", "params": [], "id": 1, "jsonrpc": "2.0"}'
```

#### WebSocket Connection Issues
```
❌ WebSocket connection failed for ethereum: dial tcp: connection refused
```
**Solution**: Check API keys and provider status. System will automatically fall back to HTTP polling.

#### Database Connection
```
❌ Database connection failed: pq: database "usdt_indexer" does not exist
```
**Solution**: Create database and run schema:
```bash
createdb usdt_indexer
psql $DATABASE_URL < database/init/01_schema.sql
```

### Debug Mode

Enable debug logging:
```bash
export DEBUG=true
export LOG_LEVEL=debug
```

## 🚀 Performance Optimization

### Best Practices

1. **ERPC Configuration**
   - Use local ERPC instance for best performance
   - Configure upstream providers for redundancy
   - Monitor ERPC health and logs

2. **Worker Scaling**
   - Enable only needed chains to reduce resource usage
   - Monitor worker statistics for optimal scaling
   - Use database-driven chain activation

3. **WebSocket Optimization**
   - Use multiple provider API keys for higher rate limits
   - Monitor connection health and failover statistics
   - Implement proper subscription management

4. **Database Performance**
   - Regular maintenance and vacuuming
   - Index optimization for payment queries
   - Connection pooling configuration

## 📚 Additional Resources

- [API Reference](./API.md) - Complete API documentation
- [WebSocket Guide](./WEBSOCKET.md) - WebSocket implementation details
- [Confirmation System](./CONFIRMATIONS.md) - CEX-style confirmation guide
- [Deployment Guide](./DEPLOYMENT.md) - Production deployment instructions
- [Contributing](./CONTRIBUTING.md) - Development guidelines

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](../LICENSE) file for details.

## 🤝 Support

For support and questions:
- Create an issue in the repository
- Check the troubleshooting section
- Review the example applications

---

Built with ❤️ using Go and modern blockchain infrastructure.