# CEX-Style Confirmation System

Complete guide to the enterprise-grade payment confirmation system with chain-specific security requirements and real-time monitoring.

## 🏦 Overview

The confirmation system provides the same level of security used by major cryptocurrency exchanges, with automatic monitoring of payment confirmations and configurable thresholds per blockchain network.

## 🔒 Security Model

### Confirmation Requirements

Different blockchain networks require different confirmation thresholds based on their security characteristics:

| Blockchain | Confirmations | Block Time | Confirmation Time | Rationale |
|------------|---------------|------------|-------------------|-----------|
| **Ethereum** | 12 | ~12 seconds | ~2.4 minutes | Standard for high-value transactions |
| **Polygon** | 20 | ~2 seconds | ~40 seconds | Higher count due to faster blocks |
| **BSC** | 15 | ~3 seconds | ~45 seconds | Balanced security for BSC network |
| **Arbitrum** | 10 | ~0.25 seconds | ~2.5 seconds | L2 optimistic rollup security |

### Risk Assessment

The confirmation requirements are based on:

1. **Network Hash Rate**: Higher hash rate = fewer confirmations needed
2. **Block Time**: Faster blocks = more confirmations for same time
3. **Attack Cost**: Economic cost of reorganizing the chain
4. **Historical Stability**: Network's track record of stability

## 🏗️ Architecture

### System Components

```
┌─────────────────────────────────────────────────────────────┐
│                 Confirmation Manager                        │
├─────────────────────────────────────────────────────────────┤
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐        │
│  │  Ethereum   │  │   Polygon   │  │     BSC     │        │
│  │   Worker    │  │   Worker    │  │   Worker    │        │
│  │  (12 conf)  │  │  (20 conf)  │  │  (15 conf)  │        │
│  └─────────────┘  └─────────────┘  └─────────────┘        │
│                    ┌─────────────┐                         │
│                    │  Arbitrum   │                         │
│                    │   Worker    │                         │
│                    │  (10 conf)  │                         │
│                    └─────────────┘                         │
├─────────────────────────────────────────────────────────────┤
│              Database & Status Updates                     │
│  ┌─────────────────────────────────────────────────────────┐│
│  │  payments table: status progression                    ││
│  │  pending → confirming → confirmed                      ││
│  └─────────────────────────────────────────────────────────┘│
├─────────────────────────────────────────────────────────────┤
│                 Webhook Notifications                      │
│  ┌─────────────────────────────────────────────────────────┐│
│  │  Real-time alerts when payments reach confirmation     ││
│  └─────────────────────────────────────────────────────────┘│
└─────────────────────────────────────────────────────────────┘
```

### Confirmation Flow

```mermaid
sequenceDiagram
    participant P as Payment Detection
    participant DB as Database
    participant CM as Confirmation Manager
    participant BC as Blockchain Client
    participant WH as Webhook System

    P->>DB: Store payment (status: pending)
    CM->>DB: Query pending payments
    CM->>BC: Get current block number
    CM->>CM: Calculate confirmations

    alt Confirmations < Required
        CM->>DB: Update confirmations count
    else Confirmations >= Required
        CM->>DB: Update status to confirmed
        CM->>WH: Trigger payment.confirmed webhook
    end
```

## ⚙️ Configuration

### Environment Setup

```bash
# Confirmation system is automatically configured
# Chain-specific requirements are built-in
# Custom requirements can be set via API
```

### Chain Configuration

```go
// Default confirmation requirements
var DefaultConfirmationRequirements = map[string]int{
    "ethereum": 12,
    "polygon":  20,
    "bsc":      15,
    "arbitrum": 10,
}
```

### Custom Requirements

You can override default confirmation requirements:

```go
// Via API
POST /api/v1/confirmations/requirements
{
    "ethereum": 6,    // Reduced for testing
    "polygon": 30     // Increased for high-value transactions
}

// Via Code
manager.SetConfirmationRequirement("ethereum", 6)
manager.SetConfirmationRequirement("polygon", 30)
```

## 🔄 Payment Lifecycle

### Status Progression

1. **Detection**: Payment found in blockchain logs
   ```json
   {
     "status": "pending",
     "confirmations": 0,
     "required": 12,
     "progress": 0.0
   }
   ```

2. **Monitoring**: Confirmation count increases
   ```json
   {
     "status": "pending",
     "confirmations": 8,
     "required": 12,
     "progress": 66.7
   }
   ```

3. **Confirmation**: Required threshold reached
   ```json
   {
     "status": "confirmed",
     "confirmations": 12,
     "required": 12,
     "progress": 100.0,
     "confirmed_at": "2025-09-22T15:30:00Z"
   }
   ```

### Database Schema

```sql
-- Payments table with confirmation tracking
CREATE TABLE payments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    chain_id INTEGER NOT NULL,
    currency_id INTEGER NOT NULL,
    block_number BIGINT NOT NULL,
    transaction_hash VARCHAR(66) NOT NULL,
    log_index INTEGER NOT NULL,

    -- Payment details
    from_address VARCHAR(42) NOT NULL,
    to_address VARCHAR(42) NOT NULL,
    amount NUMERIC(78,0) NOT NULL,      -- Raw amount (wei)
    amount_formatted DECIMAL(36,18),    -- Human-readable amount

    -- Confirmation tracking
    status VARCHAR(20) DEFAULT 'pending',
    confirmations INTEGER DEFAULT 0,
    confirmed_at TIMESTAMP,

    -- Timestamps
    timestamp TIMESTAMP NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,

    -- Prevent duplicates
    UNIQUE(chain_id, transaction_hash, log_index)
);

-- Index for confirmation queries
CREATE INDEX idx_payments_pending ON payments(chain_id, status)
WHERE status = 'pending';
```

## 🔍 Monitoring & APIs

### Real-time Confirmation Status

```http
GET /api/v1/payments/{payment_id}/confirmations
```

**Response:**
```json
{
  "payment_id": "550e8400-e29b-41d4-a716-446655440000",
  "chain_name": "ethereum",
  "transaction_hash": "0x1234567890abcdef...",
  "block_number": 18500000,
  "current_block": 18500008,
  "confirmations": 8,
  "required": 12,
  "status": "pending",
  "progress": 66.7,
  "estimated_completion": "2025-09-22T15:32:00Z",
  "last_checked": "2025-09-22T15:30:00Z"
}
```

### System Statistics

```http
GET /api/v1/confirmations/stats
```

**Response:**
```json
{
  "confirmation_manager": {
    "workers_running": 4,
    "checks_performed": 15432,
    "last_update": "2025-09-22T15:30:00Z",
    "average_check_time": "250ms"
  },
  "database_stats": {
    "total_payments": 5431,
    "pending_payments": 123,
    "confirmed_payments": 5308,
    "average_confirm_time_seconds": 150.5
  },
  "chain_stats": {
    "ethereum": {
      "pending": 45,
      "confirmed_today": 234,
      "average_confirm_time": "144s"
    },
    "polygon": {
      "pending": 12,
      "confirmed_today": 89,
      "average_confirm_time": "42s"
    }
  }
}
```

## 🔔 Webhook Integration

### Confirmation Events

The system sends webhooks for key confirmation events:

#### payment.confirmed
Triggered when a payment reaches required confirmations.

```json
{
  "event": "payment.confirmed",
  "timestamp": "2025-09-22T15:30:00Z",
  "data": {
    "payment_id": "550e8400-e29b-41d4-a716-446655440000",
    "chain_name": "ethereum",
    "transaction_hash": "0x1234567890abcdef...",
    "amount": "1000.00",
    "currency": "USDT",
    "confirmations": 12,
    "confirmed_at": "2025-09-22T15:30:00Z",
    "customer_reference": "order_12345"
  }
}
```

#### payment.failed
Triggered if a payment fails confirmation (e.g., transaction reverted).

```json
{
  "event": "payment.failed",
  "timestamp": "2025-09-22T15:30:00Z",
  "data": {
    "payment_id": "550e8400-e29b-41d4-a716-446655440000",
    "chain_name": "ethereum",
    "transaction_hash": "0x1234567890abcdef...",
    "reason": "transaction_reverted",
    "details": "Transaction was reverted in block reorganization"
  }
}
```

### Webhook Configuration

```http
POST /api/v1/webhooks
{
  "url": "https://your-server.com/webhooks/payments",
  "events": ["payment.confirmed", "payment.failed"],
  "secret": "webhook_secret_key",
  "active": true
}
```

## ⚡ Performance Optimization

### Worker Management

The confirmation manager runs background workers for each active chain:

```go
type ConfirmationManager struct {
    db                *database.Client
    config            *config.Config
    workers           map[string]*ConfirmationWorker
    requirements      map[string]int
    checkInterval     time.Duration
    webhookManager    *WebhookManager
}
```

### Batch Processing

Workers process confirmations in batches for efficiency:

```go
// Get pending payments for chain
pendingPayments, err := cm.db.GetPendingPaymentsByChain(ctx, chainID)

// Get current block number once
currentBlock, err := client.GetLatestBlockNumber(ctx)

// Process all payments in batch
for _, payment := range pendingPayments {
    confirmations := currentBlock - payment.BlockNumber
    // Update confirmation status
}
```

### Database Optimization

Efficient queries using proper indexing:

```sql
-- Fast lookup of pending payments by chain
SELECT * FROM payments
WHERE chain_id = $1 AND status = 'pending'
ORDER BY block_number ASC;

-- Index ensures fast execution
CREATE INDEX idx_payments_pending ON payments(chain_id, status)
WHERE status = 'pending';
```

## 🎯 Best Practices

### Security Considerations

1. **Conservative Defaults**: Use higher confirmation counts for high-value transactions
2. **Dynamic Adjustment**: Adjust requirements based on network conditions
3. **Manual Override**: Provide emergency manual confirmation for exceptional cases
4. **Audit Trail**: Log all confirmation decisions for compliance

### Performance Optimization

1. **Efficient Polling**: Check confirmations every 30 seconds (configurable)
2. **Batch Processing**: Process multiple payments per database query
3. **Caching**: Cache current block numbers to reduce RPC calls
4. **Indexing**: Proper database indexes for fast confirmation queries

### Monitoring & Alerting

1. **Health Checks**: Monitor worker health and response times
2. **Stuck Payments**: Alert on payments pending too long
3. **Chain Issues**: Alert on blockchain connectivity problems
4. **Performance**: Monitor confirmation processing times

## 🚨 Error Handling

### Common Scenarios

#### Blockchain Connectivity Issues
```
❌ Failed to get latest block: connection timeout
```
**Response**: Continue with last known block, retry with exponential backoff

#### Database Connectivity Issues
```
❌ Failed to update payment confirmations: database unavailable
```
**Response**: Queue updates, retry when database available

#### Chain Reorganization
```
⚠️ Block reorganization detected: block 18500000 changed
```
**Response**: Reprocess affected payments, adjust confirmation counts

### Recovery Strategies

1. **Automatic Retry**: Exponential backoff for temporary failures
2. **Graceful Degradation**: Continue operation with reduced functionality
3. **Manual Intervention**: Provide admin interface for manual resolution
4. **State Recovery**: Reconstruct state from blockchain on restart

## 📊 Metrics & Analytics

### Key Performance Indicators

- **Average Confirmation Time**: Time from detection to confirmation
- **Pending Payment Count**: Number of payments awaiting confirmation
- **Worker Health**: Success rate of confirmation checks
- **Chain Synchronization**: How close workers are to current block

### Custom Metrics

```go
// Prometheus metrics example
var (
    confirmationDuration = prometheus.NewHistogramVec(
        prometheus.HistogramOpts{
            Name: "payment_confirmation_duration_seconds",
            Help: "Time taken for payment confirmation",
        },
        []string{"chain", "currency"},
    )

    pendingPaymentsGauge = prometheus.NewGaugeVec(
        prometheus.GaugeOpts{
            Name: "pending_payments_total",
            Help: "Number of pending payments",
        },
        []string{"chain"},
    )
)
```

## 🔧 Advanced Configuration

### Custom Confirmation Logic

```go
// Custom confirmation logic for specific use cases
type CustomConfirmationRule struct {
    MinAmount     *big.Int  // Minimum amount for rule
    MaxAmount     *big.Int  // Maximum amount for rule
    Confirmations int       // Required confirmations
    VIPCustomer   bool      // Reduced confirmations for VIP
}

// Risk-based confirmation requirements
func (cm *ConfirmationManager) GetRequiredConfirmations(
    payment *Payment,
    customer *Customer,
) int {
    base := cm.requirements[payment.ChainName]

    // High-value transactions need more confirmations
    if payment.AmountUSD.Cmp(big.NewInt(10000)) > 0 {
        return base + 5
    }

    // VIP customers get reduced confirmations
    if customer.IsVIP {
        return int(float64(base) * 0.7)
    }

    return base
}
```

### Integration Examples

#### E-commerce Platform
```go
// Update order status when payment confirmed
func handlePaymentConfirmed(webhook *PaymentWebhook) {
    order := getOrder(webhook.CustomerReference)
    if order != nil {
        order.Status = "paid"
        order.PaymentConfirmedAt = webhook.ConfirmedAt
        updateOrder(order)

        // Start fulfillment process
        startFulfillment(order)
    }
}
```

#### Exchange Platform
```go
// Credit user account when deposit confirmed
func handleDepositConfirmed(webhook *PaymentWebhook) {
    user := getUserByAddress(webhook.ToAddress)
    if user != nil {
        creditAmount := parseAmount(webhook.Amount, webhook.Currency)

        // Credit user account
        user.Balance = user.Balance.Add(creditAmount)
        updateUserBalance(user)

        // Send notification
        sendNotification(user, "Deposit confirmed", webhook.Amount)
    }
}
```

## 🛠️ Troubleshooting

### Diagnostic Commands

```bash
# Check confirmation manager status
curl -H "Authorization: Bearer api_key" \
  http://localhost:8080/api/v1/confirmations/stats

# Get payment confirmation details
curl -H "Authorization: Bearer api_key" \
  http://localhost:8080/api/v1/payments/{id}/confirmations

# Monitor confirmation processing
go run examples/test-confirmation-system/main.go
```

### Common Issues

#### Slow Confirmation Processing
**Symptoms**: High average confirmation time
**Causes**: Blockchain congestion, RPC rate limits
**Solutions**: Optimize RPC calls, use multiple providers

#### Stuck Pending Payments
**Symptoms**: Payments remain pending for extended periods
**Causes**: Chain reorganization, RPC connectivity issues
**Solutions**: Manual reprocessing, blockchain resync

#### High Resource Usage
**Symptoms**: High CPU/memory usage by workers
**Causes**: Too frequent checks, large batch sizes
**Solutions**: Optimize check intervals, reduce batch sizes

This confirmation system provides enterprise-grade security and reliability for payment processing, ensuring that your application maintains the same security standards as major cryptocurrency exchanges.