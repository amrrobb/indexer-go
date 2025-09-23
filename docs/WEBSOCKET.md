# WebSocket Resilience Guide

Complete guide to the multi-provider WebSocket implementation with automatic failover and HTTP polling fallback.

## 🏗️ Architecture Overview

The WebSocket system provides real-time blockchain event streaming with maximum reliability through a multi-tier failover architecture:

```
┌─────────────────────────────────────────────────────────────┐
│                    Real-time Events                        │
├─────────────────────────────────────────────────────────────┤
│  WebSocket Providers (Ordered by Priority)                 │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐        │
│  │    DRPC     │→ │   Alchemy   │→ │   Infura    │        │
│  │  (Primary)  │  │ (Secondary) │  │ (Tertiary)  │        │
│  └─────────────┘  └─────────────┘  └─────────────┘        │
├─────────────────────────────────────────────────────────────┤
│                    HTTP Polling Fallback                   │
│  ┌─────────────┐  ┌─────────────────────────────────────┐  │
│  │ Local ERPC  │→ │        Public RPC Endpoints         │  │
│  │ (Preferred) │  │           (Final Fallback)          │  │
│  └─────────────┘  └─────────────────────────────────────┘  │
└─────────────────────────────────────────────────────────────┘
```

## 🔗 Provider Configuration

### WebSocket Providers

#### 1. DRPC (Primary)
- **URL Format**: `wss://{chain}.drpc.org/ogrpc?network={chain}&dkey={API_KEY}`
- **Supported Chains**: Ethereum, Polygon, BSC, Arbitrum
- **Features**: High reliability, good performance
- **Rate Limits**: Generous limits for WebSocket connections

**Example URLs:**
```
Ethereum: wss://eth.drpc.org/ogrpc?network=eth&dkey=your_api_key
Polygon:  wss://polygon.drpc.org/ogrpc?network=polygon&dkey=your_api_key
BSC:      wss://bsc.drpc.org/ogrpc?network=bsc&dkey=your_api_key
Arbitrum: wss://arbitrum.drpc.org/ogrpc?network=arbitrum&dkey=your_api_key
```

#### 2. Alchemy (Secondary)
- **URL Format**: `wss://{network}.g.alchemy.com/v2/{API_KEY}`
- **Supported Chains**: Ethereum, Polygon, Arbitrum (BSC not supported)
- **Features**: Excellent infrastructure, comprehensive features
- **Rate Limits**: Based on plan tier

**Example URLs:**
```
Ethereum: wss://eth-mainnet.g.alchemy.com/v2/your_api_key
Polygon:  wss://polygon-mainnet.g.alchemy.com/v2/your_api_key
Arbitrum: wss://arb-mainnet.g.alchemy.com/v2/your_api_key
```

#### 3. Infura (Tertiary)
- **URL Format**: `wss://{network}.infura.io/ws/v3/{API_KEY}`
- **Supported Chains**: Ethereum, Polygon, Arbitrum (BSC not supported)
- **Features**: Reliable, widely used
- **Rate Limits**: Based on plan tier

**Example URLs:**
```
Ethereum: wss://mainnet.infura.io/ws/v3/your_api_key
Polygon:  wss://polygon-mainnet.infura.io/ws/v3/your_api_key
Arbitrum: wss://arbitrum-mainnet.infura.io/ws/v3/your_api_key
```

### HTTP Polling Fallback

#### 1. Local ERPC (Preferred)
- **URL Format**: `http://localhost:9000/main/evm/{chain_id}`
- **Supported Chains**: All EVM chains
- **Features**: Low latency, high reliability, local control
- **Rate Limits**: No limits (local instance)

**Example URLs:**
```
Ethereum: http://localhost:9000/main/evm/1
Polygon:  http://localhost:9000/main/evm/137
BSC:      http://localhost:9000/main/evm/56
Arbitrum: http://localhost:9000/main/evm/42161
```

#### 2. Public RPC (Final Fallback)
- **URL Format**: Provider-specific
- **Supported Chains**: All configured chains
- **Features**: Always available, slower response times
- **Rate Limits**: Varies by provider

## ⚙️ Configuration

### Environment Variables

```bash
# Multi-Provider WebSocket API Keys
DRPC_API_KEY=your_drpc_api_key_here
ALCHEMY_API_KEY=your_alchemy_api_key_here
INFURA_API_KEY=your_infura_api_key_here

# Local ERPC Configuration
ERPC_BASE_URL=http://localhost:9000
ERPC_API_KEY=  # Empty for local instance
```

### Chain Configuration

Each chain is configured with appropriate provider mappings:

```go
// Ethereum configuration
ethereum := &ChainConfig{
    Name:          "Ethereum",
    ChainID:       1,
    RPCURL:        "https://eth.llamarpc.com",  // Fallback
    USDTAddress:   "0xdAC17F958D2ee523a2206206994597C13D831ec7",
    ERPCChainName: "ethereum",
}
```

## 🔄 Failover Logic

### WebSocket Connection Flow

1. **Primary Connection**: Attempt DRPC WebSocket
   ```
   Try: wss://eth.drpc.org/ogrpc?network=eth&dkey=API_KEY
   ```

2. **Secondary Connection**: If DRPC fails, try Alchemy
   ```
   Try: wss://eth-mainnet.g.alchemy.com/v2/API_KEY
   ```

3. **Tertiary Connection**: If Alchemy fails, try Infura
   ```
   Try: wss://mainnet.infura.io/ws/v3/API_KEY
   ```

4. **HTTP Polling Fallback**: If all WebSockets fail
   ```
   Switch to: HTTP polling with 5-second intervals
   Primary: http://localhost:9000/main/evm/1
   Fallback: https://eth.llamarpc.com
   ```

### Automatic Recovery

The system continuously attempts to re-establish WebSocket connections:

- **Health Checks**: Every 30 seconds
- **Reconnection Attempts**: Up to 10 per provider
- **Exponential Backoff**: 1s → 2s → 4s → ... → 30s (max)
- **Provider Rotation**: Tries all providers before HTTP fallback

## 📊 Connection Statistics

### Available Metrics

```go
type WebSocketStats struct {
    IsConnected       bool          `json:"is_connected"`
    CurrentProvider   string        `json:"current_provider"`
    ConnectionCount   int64         `json:"connection_count"`
    ReconnectionCount int64         `json:"reconnection_count"`
    LastReconnect     time.Time     `json:"last_reconnect"`
    TotalDowntime     time.Duration `json:"total_downtime"`
    AvailableURLs     int           `json:"available_urls"`
    FallbackMode      bool          `json:"fallback_mode"`
    IsPollingMode     bool          `json:"is_polling_mode"`
}
```

### Example Statistics Response

```json
{
  "is_connected": true,
  "current_provider": "wss://eth.drpc.org/ogrpc?network=eth&dkey=***",
  "connection_count": 15,
  "reconnection_count": 3,
  "last_reconnect": "2025-09-22T14:30:00Z",
  "total_downtime": "45s",
  "available_urls": 3,
  "fallback_mode": false,
  "is_polling_mode": false
}
```

## 🛠️ Implementation Details

### WebSocket Client Structure

```go
type WebSocketClient struct {
    // Configuration
    chainConfig *config.ChainConfig
    mainConfig  *config.Config
    wsURLs      []string

    // Connection management
    currentClient    *ethclient.Client
    currentRPCClient *rpc.Client
    currentURLIndex  int
    isConnected      bool

    // HTTP Polling Fallback
    httpClient       *ethclient.Client
    isPollingMode    bool
    pollingInterval  time.Duration

    // Subscriptions
    subscriptions map[string]ethereum.Subscription
    logsChan      chan types.Log
    headersChan   chan *types.Header

    // Statistics
    connectionCount   int64
    reconnectionCount int64
    totalDowntime     time.Duration
    fallbackMode      bool
}
```

### Subscription Management

The system automatically manages subscriptions across provider switches:

#### Log Subscriptions
```go
// Subscribe to USDT transfer events
addresses := []common.Address{usdtAddress}
topics := []common.Hash{transferEventTopic}
logsChan, err := client.SubscribeToLogs(addresses, topics)
```

#### Block Header Subscriptions
```go
// Subscribe to new block headers
headersChan, err := client.SubscribeToNewHeads()
```

### Automatic Resubscription

When a WebSocket connection is lost and restored:

1. **Detect Connection Loss**: Monitor subscription error channels
2. **Attempt Reconnection**: Try next available provider
3. **Reestablish Subscriptions**: Automatically recreate all active subscriptions
4. **Resume Event Flow**: Continue processing events seamlessly

## 🔍 Monitoring & Debugging

### Connection Health Monitoring

```go
// Check WebSocket health
stats := client.GetWebSocketStats()
if !stats.IsConnected {
    log.Printf("WebSocket disconnected, current mode: %s",
        stats.CurrentProvider)
}
```

### Real-time Event Monitoring

```go
// Monitor events from multiple sources
for {
    select {
    case header := <-headersChan:
        log.Printf("New block: %d", header.Number.Uint64())

    case logEvent := <-logsChan:
        log.Printf("USDT transfer: %s", logEvent.TxHash.Hex())

    case <-time.After(30 * time.Second):
        // Check connection health
        stats := client.GetWebSocketStats()
        log.Printf("Status: %s", stats.CurrentProvider)
    }
}
```

### Debug Logging

Enable debug mode for detailed connection logs:

```bash
export DEBUG=true
export LOG_LEVEL=debug
```

Debug output includes:
- Connection attempts and failures
- Provider switching decisions
- Subscription management events
- HTTP polling fallback activation
- Performance metrics

## 🚨 Error Handling

### Common Scenarios

#### WebSocket Connection Refused
```
❌ WebSocket connection failed: dial tcp: connection refused
```
**Automatic Response**: Try next provider in chain

#### API Rate Limit Exceeded
```
❌ WebSocket error: rate limit exceeded
```
**Automatic Response**: Switch to next provider, implement backoff

#### Network Timeout
```
❌ WebSocket timeout: context deadline exceeded
```
**Automatic Response**: Reconnect with exponential backoff

#### All WebSockets Failed
```
⚠️ All WebSocket providers failed, switching to HTTP polling
```
**Automatic Response**: Activate HTTP polling mode, continue trying WebSocket

### Recovery Strategies

1. **Provider Rotation**: Automatically try all configured providers
2. **Exponential Backoff**: Increasing delays between retry attempts
3. **Health Monitoring**: Continuous connection quality assessment
4. **Graceful Degradation**: HTTP polling maintains functionality
5. **Automatic Recovery**: Seamless return to WebSocket when available

## 🎯 Best Practices

### API Key Management
- Use separate API keys for each provider
- Monitor usage and rate limits
- Implement key rotation for production

### Connection Optimization
- Configure appropriate timeouts for your use case
- Monitor connection statistics regularly
- Set up alerting for extended downtime

### Production Deployment
- Use multiple API keys per provider for higher rate limits
- Monitor provider status pages for maintenance
- Implement custom metrics and alerting

### Performance Tuning
- Adjust polling intervals based on chain characteristics
- Optimize subscription filters to reduce bandwidth
- Monitor memory usage for long-running connections

## 📈 Performance Metrics

### Expected Performance

| Provider | Connection Time | Event Latency | Reliability |
|----------|----------------|---------------|-------------|
| DRPC | 100-200ms | 50-100ms | 99.5% |
| Alchemy | 150-300ms | 100-200ms | 99.8% |
| Infura | 200-400ms | 150-300ms | 99.7% |
| HTTP Polling | N/A | 5000ms (avg) | 99.9% |

### Optimization Tips

1. **Regional Proximity**: Use providers with servers close to your location
2. **Connection Pooling**: Reuse connections when possible
3. **Subscription Filtering**: Only subscribe to needed events
4. **Batch Processing**: Process events in batches for efficiency

## 🔧 Troubleshooting

### Diagnostic Commands

```bash
# Test WebSocket connectivity
go run examples/test-websocket-resilience/main.go

# Check connection statistics
curl -H "Authorization: Bearer api_key" \
  http://localhost:8080/api/v1/workers/ethereum/stats

# Monitor real-time events
go run examples/monitor-events/main.go
```

### Common Issues

#### High Reconnection Count
**Cause**: Network instability or provider issues
**Solution**: Check network connectivity, verify API keys

#### Stuck in Polling Mode
**Cause**: All WebSocket providers unavailable
**Solution**: Check provider status, verify API keys and network

#### Missing Events
**Cause**: Subscription not properly reestablished
**Solution**: Monitor subscription health, implement custom retry logic

#### High Memory Usage
**Cause**: Event channel backlog
**Solution**: Increase channel buffer size, optimize event processing

## 📚 Code Examples

### Basic Usage

```go
// Create WebSocket client
client := blockchain.NewWebSocketClient(chainConfig, mainConfig)

// Connect (automatically tries all providers)
err := client.Connect()
if err != nil {
    log.Printf("Connection failed: %v", err)
}

// Subscribe to events
logsChan, err := client.SubscribeToLogs(addresses, topics)
headersChan, err := client.SubscribeToNewHeads()

// Process events
for {
    select {
    case logEvent := <-logsChan:
        processTransferEvent(logEvent)
    case header := <-headersChan:
        processNewBlock(header)
    }
}
```

### Advanced Configuration

```go
// Custom WebSocket configuration
config := &WebSocketConfig{
    MaxReconnectAttempts: 15,
    ReconnectDelay:      time.Second * 2,
    HealthCheckInterval: time.Second * 45,
    PollingInterval:     time.Second * 3,
}

client := blockchain.NewWebSocketClientWithConfig(chainConfig, mainConfig, config)
```

### Statistics Monitoring

```go
// Regular health monitoring
ticker := time.NewTicker(30 * time.Second)
for range ticker.C {
    stats := client.GetWebSocketStats()

    // Log current status
    log.Printf("Provider: %s, Connected: %v, Reconnects: %d",
        stats.CurrentProvider, stats.IsConnected, stats.ReconnectionCount)

    // Alert on issues
    if stats.ReconnectionCount > 10 {
        sendAlert("High reconnection count detected")
    }

    if stats.FallbackMode {
        sendAlert("System in HTTP polling fallback mode")
    }
}
```

This WebSocket implementation provides enterprise-grade reliability for real-time blockchain event processing, ensuring your payment gateway maintains continuous operation even during provider outages or network issues.