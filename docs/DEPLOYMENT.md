# Production Deployment Guide

Complete guide for deploying the Dynamic Multi-Chain Payment Gateway to production environments.

## 🏗️ Deployment Architecture

### Recommended Production Setup

```
┌─────────────────────────────────────────────────────────────┐
│                    Load Balancer                            │
│                  (nginx/cloudflare)                         │
└──────────────────┬──────────────────────────────────────────┘
                   │
┌──────────────────▼──────────────────────────────────────────┐
│                Payment Gateway                              │
│              (Docker Container)                             │
│  ┌─────────────────────────────────────────────────────────┐│
│  │  API Server    │  Worker Manager  │  Confirmation Mgr  ││
│  │  (Port 8080)   │  (Background)    │  (Background)      ││
│  └─────────────────────────────────────────────────────────┘│
└──────────────────┬──────────────────────────────────────────┘
                   │
┌──────────────────▼──────────────────────────────────────────┐
│                Infrastructure                               │
│  ┌──────────────┐  ┌──────────────┐  ┌─────────────────┐   │
│  │ PostgreSQL   │  │    ERPC      │  │     Redis       │   │
│  │ (Primary DB) │  │ (RPC Proxy)  │  │   (Caching)     │   │
│  └──────────────┘  └──────────────┘  └─────────────────┘   │
└─────────────────────────────────────────────────────────────┘
```

## 🐳 Docker Deployment

### Docker Compose Setup

Create `docker-compose.prod.yml`:

```yaml
version: '3.8'

services:
  # Main payment gateway application
  payment-gateway:
    build:
      context: .
      dockerfile: Dockerfile.prod
    ports:
      - "8080:8080"
    environment:
      - DATABASE_URL=postgresql://indexer:${POSTGRES_PASSWORD}@postgres:5432/usdt_indexer
      - ERPC_BASE_URL=http://erpc:9000
      - DRPC_API_KEY=${DRPC_API_KEY}
      - ALCHEMY_API_KEY=${ALCHEMY_API_KEY}
      - INFURA_API_KEY=${INFURA_API_KEY}
      - API_KEY=${API_KEY}
      - WEBHOOK_SECRET=${WEBHOOK_SECRET}
      - LOG_LEVEL=info
    depends_on:
      postgres:
        condition: service_healthy
      erpc:
        condition: service_started
    restart: unless-stopped
    healthcheck:
      test: ["CMD", "curl", "-f", "http://localhost:8080/api/v1/health"]
      interval: 30s
      timeout: 10s
      retries: 3
      start_period: 40s

  # PostgreSQL database
  postgres:
    image: postgres:15-alpine
    environment:
      POSTGRES_DB: usdt_indexer
      POSTGRES_USER: indexer
      POSTGRES_PASSWORD: ${POSTGRES_PASSWORD}
    volumes:
      - postgres_data:/var/lib/postgresql/data
      - ./database/init:/docker-entrypoint-initdb.d
    ports:
      - "5432:5432"
    restart: unless-stopped
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U indexer -d usdt_indexer"]
      interval: 10s
      timeout: 5s
      retries: 5

  # ERPC for optimized RPC access
  erpc:
    image: ghcr.io/erpc/erpc:latest
    ports:
      - "9000:9000"
      - "9001:9001"
    volumes:
      - ./erpc-config.yaml:/app/erpc.yaml:ro
    command: ["./erpc-server", "--config", "/app/erpc.yaml"]
    restart: unless-stopped
    depends_on:
      - postgres

  # Redis for caching (optional but recommended)
  redis:
    image: redis:7-alpine
    ports:
      - "6379:6379"
    volumes:
      - redis_data:/data
    restart: unless-stopped
    command: redis-server --save 60 1 --loglevel warning

  # Nginx reverse proxy
  nginx:
    image: nginx:alpine
    ports:
      - "80:80"
      - "443:443"
    volumes:
      - ./nginx.conf:/etc/nginx/nginx.conf:ro
      - ./ssl:/etc/nginx/ssl:ro
    depends_on:
      - payment-gateway
    restart: unless-stopped

volumes:
  postgres_data:
  redis_data:
```

### Production Dockerfile

Create `Dockerfile.prod`:

```dockerfile
# Multi-stage build for smaller production image
FROM golang:1.21-alpine AS builder

WORKDIR /app

# Install dependencies
RUN apk add --no-cache git ca-certificates tzdata

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main cmd/gateway/main.go

# Production stage
FROM alpine:latest

# Install ca-certificates for HTTPS requests
RUN apk --no-cache add ca-certificates curl

WORKDIR /root/

# Copy the binary from builder
COPY --from=builder /app/main .

# Copy configuration files
COPY --from=builder /app/database ./database

# Create non-root user
RUN adduser -D -s /bin/sh indexer
USER indexer

# Expose port
EXPOSE 8080

# Health check
HEALTHCHECK --interval=30s --timeout=10s --start-period=5s --retries=3 \
  CMD curl -f http://localhost:8080/api/v1/health || exit 1

# Run the application
CMD ["./main"]
```

### Environment Configuration

Create `.env.prod`:

```bash
# Database Configuration
POSTGRES_PASSWORD=secure_production_password_here
DATABASE_URL=postgresql://indexer:secure_production_password_here@postgres:5432/usdt_indexer

# ERPC Configuration
ERPC_BASE_URL=http://erpc:9000
ERPC_API_KEY=

# Multi-Provider WebSocket API Keys
DRPC_API_KEY=your_production_drpc_key
ALCHEMY_API_KEY=your_production_alchemy_key
INFURA_API_KEY=your_production_infura_key

# API Authentication
API_KEY=secure_production_api_key_256_chars_min
WEBHOOK_SECRET=secure_webhook_signature_key_256_chars_min

# Application Configuration
LOG_LEVEL=info
DEBUG=false
PORT=8080

# Monitoring
METRICS_ENABLED=true
METRICS_PORT=9090
```

### ERPC Configuration

Create `erpc-config.yaml`:

```yaml
logLevel: info
server:
  httpPort: 9000
  maxTimeout: 30s

database:
  evmJsonRpcCache:
    driver: postgresql
    postgresql:
      connectionUri: postgresql://indexer:secure_production_password_here@postgres:5432/usdt_indexer
      table: rpc_cache

projects:
  - id: main
    upstreams:
      # Ethereum
      - endpoint: https://eth.drpc.org/${DRPC_API_KEY}
        chainId: 1
        type: evm
      - endpoint: https://eth-mainnet.g.alchemy.com/v2/${ALCHEMY_API_KEY}
        chainId: 1
        type: evm
      - endpoint: https://mainnet.infura.io/v3/${INFURA_API_KEY}
        chainId: 1
        type: evm

      # Polygon
      - endpoint: https://polygon.drpc.org/${DRPC_API_KEY}
        chainId: 137
        type: evm
      - endpoint: https://polygon-mainnet.g.alchemy.com/v2/${ALCHEMY_API_KEY}
        chainId: 137
        type: evm
      - endpoint: https://polygon-mainnet.infura.io/v3/${INFURA_API_KEY}
        chainId: 137
        type: evm

      # BSC
      - endpoint: https://bsc.drpc.org/${DRPC_API_KEY}
        chainId: 56
        type: evm
      - endpoint: https://bsc-dataseed1.binance.org
        chainId: 56
        type: evm

      # Arbitrum
      - endpoint: https://arbitrum.drpc.org/${DRPC_API_KEY}
        chainId: 42161
        type: evm
      - endpoint: https://arb-mainnet.g.alchemy.com/v2/${ALCHEMY_API_KEY}
        chainId: 42161
        type: evm
      - endpoint: https://arbitrum-mainnet.infura.io/v3/${INFURA_API_KEY}
        chainId: 42161
        type: evm

    rateLimitBudget: 1000000
```

### Nginx Configuration

Create `nginx.conf`:

```nginx
events {
    worker_connections 1024;
}

http {
    upstream payment_gateway {
        server payment-gateway:8080;
    }

    # Rate limiting
    limit_req_zone $binary_remote_addr zone=api:10m rate=10r/s;
    limit_req_zone $binary_remote_addr zone=webhook:10m rate=5r/s;

    server {
        listen 80;
        server_name your-domain.com;

        # Redirect to HTTPS
        return 301 https://$server_name$request_uri;
    }

    server {
        listen 443 ssl http2;
        server_name your-domain.com;

        # SSL Configuration
        ssl_certificate /etc/nginx/ssl/cert.pem;
        ssl_certificate_key /etc/nginx/ssl/key.pem;
        ssl_protocols TLSv1.2 TLSv1.3;
        ssl_ciphers ECDHE-RSA-AES256-GCM-SHA512:DHE-RSA-AES256-GCM-SHA512;

        # Security headers
        add_header X-Content-Type-Options nosniff;
        add_header X-Frame-Options DENY;
        add_header X-XSS-Protection "1; mode=block";
        add_header Strict-Transport-Security "max-age=63072000; includeSubDomains; preload";

        # API endpoints
        location /api/ {
            limit_req zone=api burst=20 nodelay;
            proxy_pass http://payment_gateway;
            proxy_set_header Host $host;
            proxy_set_header X-Real-IP $remote_addr;
            proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
            proxy_set_header X-Forwarded-Proto $scheme;

            # Timeouts
            proxy_connect_timeout 30s;
            proxy_send_timeout 30s;
            proxy_read_timeout 30s;
        }

        # Webhook endpoints (separate rate limit)
        location /api/v1/webhooks {
            limit_req zone=webhook burst=10 nodelay;
            proxy_pass http://payment_gateway;
            proxy_set_header Host $host;
            proxy_set_header X-Real-IP $remote_addr;
            proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
            proxy_set_header X-Forwarded-Proto $scheme;
        }

        # Health check (no rate limit)
        location /api/v1/health {
            proxy_pass http://payment_gateway;
            access_log off;
        }

        # Metrics endpoint (restricted access)
        location /metrics {
            allow 10.0.0.0/8;    # Internal networks only
            deny all;
            proxy_pass http://payment_gateway;
        }
    }
}
```

## ☁️ Cloud Deployment

### AWS Deployment

#### ECS with Fargate
```yaml
# ecs-task-definition.json
{
  "family": "payment-gateway",
  "networkMode": "awsvpc",
  "requiresCompatibilities": ["FARGATE"],
  "cpu": "1024",
  "memory": "2048",
  "executionRoleArn": "arn:aws:iam::account:role/ecsTaskExecutionRole",
  "taskRoleArn": "arn:aws:iam::account:role/ecsTaskRole",
  "containerDefinitions": [
    {
      "name": "payment-gateway",
      "image": "your-account.dkr.ecr.region.amazonaws.com/payment-gateway:latest",
      "portMappings": [
        {
          "containerPort": 8080,
          "protocol": "tcp"
        }
      ],
      "environment": [
        {
          "name": "DATABASE_URL",
          "value": "postgresql://user:pass@rds-endpoint:5432/usdt_indexer"
        }
      ],
      "secrets": [
        {
          "name": "API_KEY",
          "valueFrom": "arn:aws:secretsmanager:region:account:secret:payment-gateway/api-key"
        }
      ],
      "logConfiguration": {
        "logDriver": "awslogs",
        "options": {
          "awslogs-group": "/ecs/payment-gateway",
          "awslogs-region": "us-west-2",
          "awslogs-stream-prefix": "ecs"
        }
      },
      "healthCheck": {
        "command": ["CMD-SHELL", "curl -f http://localhost:8080/api/v1/health || exit 1"],
        "interval": 30,
        "timeout": 5,
        "retries": 3,
        "startPeriod": 60
      }
    }
  ]
}
```

#### RDS Configuration
```yaml
# CloudFormation template snippet
PaymentGatewayDB:
  Type: AWS::RDS::DBInstance
  Properties:
    DBInstanceIdentifier: payment-gateway-db
    DBInstanceClass: db.t3.medium
    Engine: postgres
    EngineVersion: '15.4'
    AllocatedStorage: 100
    StorageType: gp2
    StorageEncrypted: true
    DatabaseName: usdt_indexer
    MasterUsername: indexer
    MasterUserPassword: !Ref DBPassword
    VPCSecurityGroups:
      - !Ref DatabaseSecurityGroup
    DBSubnetGroupName: !Ref DBSubnetGroup
    BackupRetentionPeriod: 7
    PreferredBackupWindow: "03:00-04:00"
    PreferredMaintenanceWindow: "sun:04:00-sun:05:00"
    DeletionProtection: true
```

### Google Cloud Platform

#### Cloud Run Deployment
```yaml
# cloud-run-service.yaml
apiVersion: serving.knative.dev/v1
kind: Service
metadata:
  name: payment-gateway
  annotations:
    run.googleapis.com/ingress: all
spec:
  template:
    metadata:
      annotations:
        run.googleapis.com/cpu-throttling: "false"
        run.googleapis.com/memory: "2Gi"
        run.googleapis.com/cpu: "1000m"
    spec:
      containerConcurrency: 1000
      timeoutSeconds: 300
      containers:
      - image: gcr.io/your-project/payment-gateway:latest
        ports:
        - containerPort: 8080
        env:
        - name: DATABASE_URL
          valueFrom:
            secretKeyRef:
              name: payment-gateway-secrets
              key: database-url
        resources:
          limits:
            cpu: "1000m"
            memory: "2Gi"
        livenessProbe:
          httpGet:
            path: /api/v1/health
            port: 8080
          initialDelaySeconds: 30
          periodSeconds: 10
```

### Kubernetes Deployment

#### Deployment Manifest
```yaml
# k8s-deployment.yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: payment-gateway
  labels:
    app: payment-gateway
spec:
  replicas: 3
  selector:
    matchLabels:
      app: payment-gateway
  template:
    metadata:
      labels:
        app: payment-gateway
    spec:
      containers:
      - name: payment-gateway
        image: payment-gateway:latest
        ports:
        - containerPort: 8080
        env:
        - name: DATABASE_URL
          valueFrom:
            secretKeyRef:
              name: payment-gateway-secrets
              key: database-url
        - name: API_KEY
          valueFrom:
            secretKeyRef:
              name: payment-gateway-secrets
              key: api-key
        resources:
          requests:
            memory: "1Gi"
            cpu: "500m"
          limits:
            memory: "2Gi"
            cpu: "1000m"
        livenessProbe:
          httpGet:
            path: /api/v1/health
            port: 8080
          initialDelaySeconds: 30
          periodSeconds: 10
        readinessProbe:
          httpGet:
            path: /api/v1/health
            port: 8080
          initialDelaySeconds: 5
          periodSeconds: 5
---
apiVersion: v1
kind: Service
metadata:
  name: payment-gateway-service
spec:
  selector:
    app: payment-gateway
  ports:
  - protocol: TCP
    port: 80
    targetPort: 8080
  type: LoadBalancer
```

## 🔒 Security Configuration

### API Key Management

```bash
# Generate secure API keys
API_KEY=$(openssl rand -hex 64)
WEBHOOK_SECRET=$(openssl rand -hex 64)

# Store in secrets manager
aws secretsmanager create-secret \
  --name "payment-gateway/api-key" \
  --secret-string "$API_KEY"

aws secretsmanager create-secret \
  --name "payment-gateway/webhook-secret" \
  --secret-string "$WEBHOOK_SECRET"
```

### Database Security

```sql
-- Create read-only user for monitoring
CREATE USER monitoring WITH PASSWORD 'monitoring_password';
GRANT CONNECT ON DATABASE usdt_indexer TO monitoring;
GRANT USAGE ON SCHEMA public TO monitoring;
GRANT SELECT ON ALL TABLES IN SCHEMA public TO monitoring;

-- Create application user with minimal privileges
CREATE USER app_user WITH PASSWORD 'app_password';
GRANT CONNECT ON DATABASE usdt_indexer TO app_user;
GRANT USAGE ON SCHEMA public TO app_user;
GRANT SELECT, INSERT, UPDATE ON ALL TABLES IN SCHEMA public TO app_user;
GRANT USAGE ON ALL SEQUENCES IN SCHEMA public TO app_user;
```

### Network Security

```bash
# Firewall rules (example for UFW)
ufw default deny incoming
ufw default allow outgoing
ufw allow 22/tcp   # SSH
ufw allow 80/tcp   # HTTP
ufw allow 443/tcp  # HTTPS
ufw enable

# Internal services (Docker networks)
# PostgreSQL: 5432 (internal only)
# ERPC: 9000 (internal only)
# Redis: 6379 (internal only)
```

## 📊 Monitoring & Observability

### Prometheus Configuration

```yaml
# prometheus.yml
global:
  scrape_interval: 15s

scrape_configs:
  - job_name: 'payment-gateway'
    static_configs:
      - targets: ['payment-gateway:9090']
    metrics_path: /metrics
    scrape_interval: 10s

  - job_name: 'postgres'
    static_configs:
      - targets: ['postgres-exporter:9187']

  - job_name: 'redis'
    static_configs:
      - targets: ['redis-exporter:9121']
```

### Grafana Dashboard

Key metrics to monitor:

- **Worker Health**: Active workers, success rate
- **Payment Processing**: Payments per minute, confirmation times
- **WebSocket Status**: Connection status, provider failover
- **Database Performance**: Query times, connection pool usage
- **API Performance**: Request rate, response times, error rate

### Alerting Rules

```yaml
# alerting-rules.yml
groups:
  - name: payment-gateway
    rules:
      - alert: WorkerDown
        expr: payment_gateway_workers_active < 1
        for: 1m
        labels:
          severity: critical
        annotations:
          summary: "Payment gateway worker is down"

      - alert: HighErrorRate
        expr: rate(payment_gateway_errors_total[5m]) > 0.1
        for: 2m
        labels:
          severity: warning
        annotations:
          summary: "High error rate detected"

      - alert: DatabaseConnectionFailed
        expr: payment_gateway_database_connected == 0
        for: 30s
        labels:
          severity: critical
        annotations:
          summary: "Database connection failed"

      - alert: WebSocketAllDown
        expr: payment_gateway_websocket_connected == 0
        for: 2m
        labels:
          severity: warning
        annotations:
          summary: "All WebSocket connections failed"
```

## 🔧 Maintenance & Operations

### Database Maintenance

```bash
# Automated backup script
#!/bin/bash
BACKUP_DIR="/backups"
DATE=$(date +%Y%m%d_%H%M%S)
BACKUP_FILE="$BACKUP_DIR/usdt_indexer_$DATE.sql"

# Create backup
pg_dump $DATABASE_URL > $BACKUP_FILE

# Compress backup
gzip $BACKUP_FILE

# Upload to S3 (optional)
aws s3 cp $BACKUP_FILE.gz s3://your-backup-bucket/database/

# Clean old backups (keep 30 days)
find $BACKUP_DIR -name "*.sql.gz" -mtime +30 -delete
```

### Log Management

```yaml
# docker-compose logging configuration
services:
  payment-gateway:
    logging:
      driver: "json-file"
      options:
        max-size: "10m"
        max-file: "3"
```

### Health Checks

```bash
#!/bin/bash
# health-check.sh

# Check API health
if ! curl -f http://localhost:8080/api/v1/health > /dev/null 2>&1; then
    echo "API health check failed"
    exit 1
fi

# Check database connectivity
if ! pg_isready -h localhost -p 5432 -U indexer > /dev/null 2>&1; then
    echo "Database health check failed"
    exit 1
fi

# Check ERPC connectivity
if ! curl -f http://localhost:9000/main/evm/1 \
    -H "Content-Type: application/json" \
    -d '{"method":"eth_chainId","params":[],"id":1,"jsonrpc":"2.0"}' \
    > /dev/null 2>&1; then
    echo "ERPC health check failed"
    exit 1
fi

echo "All health checks passed"
```

## 🚀 Scaling Considerations

### Horizontal Scaling

- **Stateless Design**: Application is stateless and can be scaled horizontally
- **Database Connection Pooling**: Use connection pooling for multiple instances
- **Load Balancing**: Use load balancer to distribute requests across instances

### Vertical Scaling

Resource requirements by load:

| Load Level | CPU | Memory | Database | Storage |
|------------|-----|--------|----------|---------|
| Light | 0.5 CPU | 1GB RAM | db.t3.micro | 20GB |
| Medium | 1 CPU | 2GB RAM | db.t3.small | 100GB |
| Heavy | 2 CPU | 4GB RAM | db.t3.medium | 500GB |
| Enterprise | 4+ CPU | 8+ GB RAM | db.t3.large+ | 1TB+ |

### Performance Optimization

```go
// Production configuration adjustments
func ProductionConfig() *Config {
    return &Config{
        // Increase worker check intervals for high throughput
        ConfirmationCheckInterval: 15 * time.Second,

        // Optimize database connection pool
        MaxOpenConns: 50,
        MaxIdleConns: 10,
        ConnMaxLifetime: 10 * time.Minute,

        // Increase batch sizes for efficiency
        PaymentBatchSize: 500,
        BlockBatchSize:   100,

        // WebSocket optimizations
        WebSocketBufferSize: 1000,
        ReconnectMaxRetries: 20,
    }
}
```

## 📋 Deployment Checklist

### Pre-deployment

- [ ] **Environment Variables**: All production secrets configured
- [ ] **Database Schema**: Latest migrations applied
- [ ] **SSL Certificates**: Valid certificates installed
- [ ] **API Keys**: All provider API keys tested
- [ ] **Monitoring**: Prometheus/Grafana configured
- [ ] **Alerting**: Alert rules configured and tested
- [ ] **Backups**: Automated backup system configured

### Deployment

- [ ] **Blue-Green Deployment**: Zero-downtime deployment strategy
- [ ] **Health Checks**: All health checks passing
- [ ] **Load Testing**: Performance testing completed
- [ ] **Rollback Plan**: Rollback procedure tested

### Post-deployment

- [ ] **Monitoring**: All metrics showing healthy status
- [ ] **Logs**: Log aggregation working correctly
- [ ] **API Testing**: All endpoints responding correctly
- [ ] **WebSocket Connectivity**: All providers connecting
- [ ] **Database Performance**: Query performance within SLA
- [ ] **Payment Processing**: End-to-end payment flow tested

This deployment guide provides a complete framework for running the payment gateway in production with enterprise-grade reliability, security, and monitoring.