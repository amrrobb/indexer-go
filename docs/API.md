# API Reference

Complete REST API documentation for the Dynamic Multi-Chain Payment Gateway.

## Base URL

```
http://localhost:8080/api/v1
```

## Authentication

All protected endpoints require authentication using one of the following methods:

### Bearer Token
```http
Authorization: Bearer your_api_key_here
```

### API Key
```http
Authorization: ApiKey your_api_key_here
```

## Response Format

All API responses follow this standard format:

### Success Response
```json
{
  "data": {
    // Response data
  },
  "timestamp": "2025-09-22T15:17:53Z"
}
```

### Error Response
```json
{
  "error": "Error message",
  "status": 400,
  "timestamp": "2025-09-22T15:17:53Z",
  "details": "Additional error details"
}
```

## Endpoints

### 🔍 Health & Status

#### Health Check
Check if the service is running and healthy.

**Endpoint:** `GET /health`
**Authentication:** None required
**Rate Limit:** Unlimited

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

#### Server Status
Get detailed server status including worker information.

**Endpoint:** `GET /status`
**Authentication:** Required

**Response:**
```json
{
  "status": "operational",
  "timestamp": "2025-09-22T15:17:53Z",
  "uptime": "2h30m15s",
  "chains_supported": 4,
  "addresses_watched": 150,
  "indexers_running": 3,
  "webhook_stats": {
    "active_workers": 5,
    "pending_webhooks": 12,
    "total_sent": 1543
  }
}
```

### ⚙️ Worker Management

#### Get Worker Statistics
Get overall worker manager statistics.

**Endpoint:** `GET /workers/stats`
**Authentication:** Required

**Response:**
```json
{
  "active_workers": 3,
  "total_chains": 4,
  "uptime": "2h30m15s",
  "total_started": 15,
  "total_stopped": 12,
  "workers": [
    {
      "chain_name": "ethereum",
      "is_running": true,
      "uptime": "1h45m30s",
      "blocks_processed": 1250,
      "payments_found": 45,
      "errors": 2,
      "last_activity": "2025-09-22T15:17:50Z"
    }
  ]
}
```

#### Get Chain Worker Statistics
Get statistics for a specific chain worker.

**Endpoint:** `GET /workers/{chain_name}/stats`
**Authentication:** Required

**Parameters:**
- `chain_name` (path): Chain name (ethereum, polygon, bsc, arbitrum)

**Response:**
```json
{
  "chain_name": "ethereum",
  "is_running": true,
  "uptime": "1h45m30s",
  "blocks_processed": 1250,
  "payments_found": 45,
  "errors": 2,
  "last_activity": "2025-09-22T15:17:50Z"
}
```

#### Enable Chain
Enable a chain and start its worker.

**Endpoint:** `POST /workers/{chain_name}/enable`
**Authentication:** Required

**Parameters:**
- `chain_name` (path): Chain name to enable

**Response:**
```json
{
  "message": "Chain ethereum enabled successfully",
  "chain_name": "ethereum",
  "enabled": true,
  "timestamp": "2025-09-22T15:17:53Z"
}
```

#### Disable Chain
Disable a chain and stop its worker.

**Endpoint:** `POST /workers/{chain_name}/disable`
**Authentication:** Required

**Parameters:**
- `chain_name` (path): Chain name to disable

**Response:**
```json
{
  "message": "Chain ethereum disabled successfully",
  "chain_name": "ethereum",
  "enabled": false,
  "timestamp": "2025-09-22T15:17:53Z"
}
```

### 🔗 Chain Management

#### Get All Chains
List all supported blockchain networks.

**Endpoint:** `GET /chains`
**Authentication:** Required

**Response:**
```json
{
  "chains": [
    {
      "id": 1,
      "name": "ethereum",
      "chain_id": 1,
      "chain_type": "EVM",
      "block_time": 12,
      "is_active": true,
      "created_at": "2025-09-22T10:00:00Z"
    },
    {
      "id": 2,
      "name": "polygon",
      "chain_id": 137,
      "chain_type": "EVM",
      "block_time": 2,
      "is_active": true,
      "created_at": "2025-09-22T10:00:00Z"
    }
  ],
  "count": 4
}
```

#### Get Chain Status
Get status and statistics for a specific chain.

**Endpoint:** `GET /chains/{chain_name}/status`
**Authentication:** Required

**Parameters:**
- `chain_name` (path): Chain name

**Response:**
```json
{
  "chain_name": "ethereum",
  "chain_id": 1,
  "chain_type": "EVM",
  "last_processed_block": 18500000,
  "indexer_running": true,
  "indexer_stats": {
    "blocks_processed": 1250,
    "payments_found": 45,
    "errors": 2,
    "last_activity": "2025-09-22T15:17:50Z"
  }
}
```

### 📍 Address Management

#### Create Watched Address
Add a new address to monitor for payments.

**Endpoint:** `POST /addresses`
**Authentication:** Required

**Request Body:**
```json
{
  "address": "0x742d35Cc6135Fa5f4B54cd18C86Fe7c0A28B4D7E",
  "chain_type": "EVM",
  "customer_id": "cust_123456",
  "label": "Customer Deposit Address"
}
```

**Response:**
```json
{
  "id": 1,
  "address": "0x742d35Cc6135Fa5f4B54cd18C86Fe7c0A28B4D7E",
  "chain_type": "EVM",
  "customer_id": "cust_123456",
  "label": "Customer Deposit Address",
  "is_active": true,
  "created_at": "2025-09-22T15:17:53Z"
}
```

#### Get Watched Addresses
List all watched addresses.

**Endpoint:** `GET /addresses`
**Authentication:** Required

**Query Parameters:**
- `chain_type` (optional): Filter by chain type (default: "EVM")

**Response:**
```json
{
  "addresses": [
    {
      "id": 1,
      "address": "0x742d35Cc6135Fa5f4B54cd18C86Fe7c0A28B4D7E",
      "chain_type": "EVM",
      "customer_id": "cust_123456",
      "label": "Customer Deposit Address",
      "is_active": true,
      "created_at": "2025-09-22T15:17:53Z"
    }
  ],
  "count": 150,
  "chain_type": "EVM"
}
```

#### Get Address Details
Get details for a specific watched address.

**Endpoint:** `GET /addresses/{address}`
**Authentication:** Required

**Parameters:**
- `address` (path): Ethereum address

**Response:**
```json
{
  "id": 1,
  "address": "0x742d35Cc6135Fa5f4B54cd18C86Fe7c0A28B4D7E",
  "chain_type": "EVM",
  "customer_id": "cust_123456",
  "label": "Customer Deposit Address",
  "is_active": true,
  "created_at": "2025-09-22T15:17:53Z",
  "total_payments": 12,
  "total_amount": "1500.50"
}
```

### 💰 Payment Management

#### Get Payments
List payments with optional filtering.

**Endpoint:** `GET /payments`
**Authentication:** Required

**Query Parameters:**
- `status` (optional): Filter by status (pending, confirmed, failed)
- `chain` (optional): Filter by chain name
- `limit` (optional): Number of results (default: 50, max: 1000)

**Response:**
```json
{
  "payments": [
    {
      "id": "550e8400-e29b-41d4-a716-446655440000",
      "chain_id": 1,
      "currency_symbol": "USDT",
      "block_number": 18500000,
      "transaction_hash": "0x1234567890abcdef...",
      "from_address": "0x1234567890123456789012345678901234567890",
      "to_address": "0x742d35Cc6135Fa5f4B54cd18C86Fe7c0A28B4D7E",
      "amount": "1000000000",
      "amount_formatted": "1000.00",
      "status": "confirmed",
      "confirmations": 12,
      "timestamp": "2025-09-22T15:17:53Z",
      "confirmed_at": "2025-09-22T15:25:53Z"
    }
  ],
  "count": 1,
  "limit": 50,
  "filters": {
    "status": null,
    "chain": null
  }
}
```

#### Get Payment Details
Get detailed information about a specific payment.

**Endpoint:** `GET /payments/{payment_id}`
**Authentication:** Required

**Parameters:**
- `payment_id` (path): UUID of the payment

**Response:**
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "chain_name": "ethereum",
  "chain_id": 1,
  "currency_symbol": "USDT",
  "block_number": 18500000,
  "transaction_hash": "0x1234567890abcdef...",
  "log_index": 125,
  "from_address": "0x1234567890123456789012345678901234567890",
  "to_address": "0x742d35Cc6135Fa5f4B54cd18C86Fe7c0A28B4D7E",
  "amount": "1000000000",
  "amount_formatted": "1000.00",
  "status": "confirmed",
  "confirmations": 12,
  "customer_reference": "order_12345",
  "timestamp": "2025-09-22T15:17:53Z",
  "created_at": "2025-09-22T15:17:53Z",
  "confirmed_at": "2025-09-22T15:25:53Z"
}
```

#### Search Payments
Search payments with advanced filtering.

**Endpoint:** `POST /payments/search`
**Authentication:** Required

**Request Body:**
```json
{
  "transaction_hash": "0x1234567890abcdef...",
  "from_address": "0x1234567890123456789012345678901234567890",
  "to_address": "0x742d35Cc6135Fa5f4B54cd18C86Fe7c0A28B4D7E",
  "amount_min": "100.00",
  "amount_max": "1000.00",
  "date_from": "2025-09-22T00:00:00Z",
  "date_to": "2025-09-22T23:59:59Z",
  "status": ["pending", "confirmed"],
  "chains": ["ethereum", "polygon"]
}
```

### 🔒 Confirmation System

#### Get Payment Confirmations
Get confirmation status for a specific payment.

**Endpoint:** `GET /payments/{payment_id}/confirmations`
**Authentication:** Required

**Parameters:**
- `payment_id` (path): UUID of the payment

**Response:**
```json
{
  "payment_id": "550e8400-e29b-41d4-a716-446655440000",
  "chain_name": "ethereum",
  "transaction_hash": "0x1234567890abcdef...",
  "block_number": 18500000,
  "current_block": 18500012,
  "confirmations": 12,
  "required": 12,
  "status": "confirmed",
  "progress": 100.0,
  "last_checked": "2025-09-22T15:25:53Z",
  "confirmed_at": "2025-09-22T15:25:53Z"
}
```

#### Get Confirmation Statistics
Get overall confirmation system statistics.

**Endpoint:** `GET /confirmations/stats`
**Authentication:** Required

**Response:**
```json
{
  "confirmation_manager": {
    "workers_running": 4,
    "checks_performed": 15432,
    "last_update": "2025-09-22T15:25:53Z"
  },
  "database_stats": {
    "total_payments": 5431,
    "pending_payments": 123,
    "confirmed_payments": 5308,
    "average_confirm_time_seconds": 150.5
  },
  "timestamp": "2025-09-22T15:25:53Z"
}
```

### 🔔 Webhook Management

#### Create Webhook
Register a new webhook endpoint.

**Endpoint:** `POST /webhooks`
**Authentication:** Required

**Request Body:**
```json
{
  "url": "https://your-server.com/webhook",
  "events": ["payment.confirmed", "payment.failed"],
  "secret": "webhook_secret_key",
  "active": true
}
```

**Response:**
```json
{
  "id": "webhook_123456",
  "url": "https://your-server.com/webhook",
  "events": ["payment.confirmed", "payment.failed"],
  "active": true,
  "created_at": "2025-09-22T15:25:53Z"
}
```

#### Get Webhooks
List all registered webhooks.

**Endpoint:** `GET /webhooks`
**Authentication:** Required

**Response:**
```json
{
  "webhooks": [
    {
      "id": "webhook_123456",
      "url": "https://your-server.com/webhook",
      "events": ["payment.confirmed", "payment.failed"],
      "active": true,
      "created_at": "2025-09-22T15:25:53Z",
      "last_triggered": "2025-09-22T15:20:00Z",
      "success_rate": 98.5
    }
  ],
  "count": 1
}
```

#### Delete Webhook
Remove a webhook endpoint.

**Endpoint:** `DELETE /webhooks/{webhook_id}`
**Authentication:** Required

**Parameters:**
- `webhook_id` (path): Webhook ID

**Response:**
```json
{
  "message": "Webhook deleted successfully",
  "webhook_id": "webhook_123456",
  "timestamp": "2025-09-22T15:25:53Z"
}
```

### 📊 Statistics

#### Get Overall Statistics
Get comprehensive system statistics.

**Endpoint:** `GET /stats`
**Authentication:** Required

**Response:**
```json
{
  "server": {
    "uptime": "2h30m15s",
    "memory_usage": "256MB",
    "goroutines": 45
  },
  "workers": {
    "active": 3,
    "total_started": 15,
    "total_stopped": 12
  },
  "payments": {
    "total": 5431,
    "pending": 123,
    "confirmed": 5308,
    "today": 234
  },
  "chains": {
    "ethereum": {
      "active": true,
      "last_block": 18500000,
      "payments_today": 145
    },
    "polygon": {
      "active": true,
      "last_block": 50123456,
      "payments_today": 89
    }
  },
  "webhooks": {
    "total_sent": 1543,
    "success_rate": 98.5,
    "pending": 12
  }
}
```

#### Get Chain Statistics
Get statistics for a specific chain.

**Endpoint:** `GET /stats/{chain_name}`
**Authentication:** Required

**Parameters:**
- `chain_name` (path): Chain name

**Response:**
```json
{
  "chain_name": "ethereum",
  "chain_id": 1,
  "is_active": true,
  "last_processed_block": 18500000,
  "blocks_processed_today": 7200,
  "payments_found_today": 145,
  "total_payments": 2341,
  "average_block_time": "12.5s",
  "connection_health": {
    "websocket": "connected",
    "provider": "DRPC",
    "last_reconnect": "2025-09-22T10:30:00Z"
  }
}
```

### 🔧 Administrative

#### Reprocess Blocks
Trigger reprocessing of specific block ranges.

**Endpoint:** `POST /admin/reprocess`
**Authentication:** Required

**Request Body:**
```json
{
  "chain_name": "ethereum",
  "from_block": 18500000,
  "to_block": 18500100,
  "force": false
}
```

**Response:**
```json
{
  "message": "Reprocessing started",
  "chain_name": "ethereum",
  "from_block": 18500000,
  "to_block": 18500100,
  "job_id": "reprocess_123456",
  "estimated_time": "5 minutes",
  "timestamp": "2025-09-22T15:25:53Z"
}
```

## Error Codes

| Code | Description |
|------|-------------|
| 400 | Bad Request - Invalid parameters |
| 401 | Unauthorized - Missing or invalid API key |
| 404 | Not Found - Resource not found |
| 409 | Conflict - Resource already exists |
| 429 | Too Many Requests - Rate limit exceeded |
| 500 | Internal Server Error - Server error |
| 503 | Service Unavailable - Service temporarily unavailable |

## Rate Limits

| Endpoint Category | Limit | Window |
|-------------------|-------|--------|
| Health checks | Unlimited | - |
| Worker management | 100 requests | 1 minute |
| Payment queries | 1000 requests | 1 minute |
| Address management | 100 requests | 1 minute |
| Webhook management | 50 requests | 1 minute |
| Administrative | 10 requests | 1 minute |

## WebSocket Events

For real-time updates, consider using WebSocket connections:

```javascript
const ws = new WebSocket('ws://localhost:8080/ws?token=your_api_key');

ws.onmessage = function(event) {
  const data = JSON.parse(event.data);
  console.log('Event:', data.type, data.payload);
};
```

### Event Types

- `payment.detected` - New payment detected
- `payment.confirmed` - Payment reached required confirmations
- `worker.started` - Chain worker started
- `worker.stopped` - Chain worker stopped
- `connection.lost` - WebSocket connection lost
- `connection.restored` - WebSocket connection restored

## SDK Examples

### cURL
```bash
# Get worker statistics
curl -H "Authorization: Bearer your_api_key" \
  http://localhost:8080/api/v1/workers/stats

# Enable ethereum chain
curl -X POST \
  -H "Authorization: Bearer your_api_key" \
  http://localhost:8080/api/v1/workers/ethereum/enable
```

### Go
```go
client := &http.Client{}
req, _ := http.NewRequest("GET", "http://localhost:8080/api/v1/workers/stats", nil)
req.Header.Set("Authorization", "Bearer your_api_key")
resp, _ := client.Do(req)
```

### JavaScript
```javascript
const response = await fetch('http://localhost:8080/api/v1/workers/stats', {
  headers: {
    'Authorization': 'Bearer your_api_key'
  }
});
const data = await response.json();
```

### Python
```python
import requests

headers = {'Authorization': 'Bearer your_api_key'}
response = requests.get('http://localhost:8080/api/v1/workers/stats', headers=headers)
data = response.json()
```