# Claude Code Tutorial: Learn Go by Building an EVM USDT Indexer

## 🎯 Learning Goals
I'm new to Go and want to learn by building a production-ready EVM indexer step by step. Please teach me Go concepts incrementally while we build toward a complete multi-chain USDT indexer.

## 📚 Tutorial Structure
Break this into **7 progressive phases**, with each phase teaching specific Go concepts:

### Phase 1: Go Basics + Simple Ethereum Connection (30 min)
**Learn:** Basic Go syntax, modules, error handling, HTTP clients

**What to build:**
```go
// Goal: Connect to Ethereum and get latest block number
package main

func main() {
    // Connect to Ethereum RPC
    // Get current block number
    // Print result
}
```

**Teach me:**
- Go module initialization (`go mod init`)
- Basic syntax (variables, functions, error handling)
- Making HTTP requests in Go
- JSON parsing with structs
- The `if err != nil` pattern
- Package imports and organization

**Expected output:** 
- Simple program that connects to Ethereum and prints latest block
- Clear explanations of each Go concept used

---

### Phase 2: Configuration & Project Structure (45 min)
**Learn:** Structs, interfaces, file organization, configuration

**What to build:**
```go
// Goal: Proper project structure with configuration
internal/
├── config/
│   └── config.go     # Chain configurations
├── client/
│   └── ethereum.go   # Ethereum client
└── main.go
```

**Teach me:**
- Go project structure best practices
- Structs and methods
- Interfaces (why and how to use them)
- Configuration with environment variables
- Error wrapping and custom error types
- The `internal/` package convention

**Expected output:**
- Clean project structure
- Configuration system for different chains
- Reusable Ethereum client with methods

---

### Phase 3: Goroutines & Concurrency Basics (1 hour)
**Learn:** Goroutines, channels, sync package

**What to build:**
```go
// Goal: Fetch multiple blocks concurrently
func fetchBlocksConcurrently(from, to uint64) {
    // Use goroutines to fetch blocks in parallel
    // Use channels to collect results
    // Handle errors properly
}
```

**Teach me:**
- What are goroutines and why use them?
- Channels basics (sending/receiving data)
- The `sync.WaitGroup` pattern
- Buffered vs unbuffered channels
- The `select` statement for channel operations
- Common concurrency patterns in Go

**Expected output:**
- Working concurrent block fetcher
- Clear understanding of Go's concurrency model
- Proper error handling in concurrent code

---

### Phase 4: Database Integration & USDT Parsing (1.5 hours)
**Learn:** Database operations, big numbers, event log parsing

**What to build:**
```go
// Goal: Parse USDT Transfer events and save to database
type Transfer struct {
    TransactionHash string
    From           string  
    To             string
    Value          *big.Int
    BlockNumber    uint64
}

func parseUSDTTransfer(log EventLog) (*Transfer, error) {
    // Parse Transfer event from Ethereum log
}
```

**Teach me:**
- Working with PostgreSQL in Go (`database/sql`, `sqlx`)
- The `big.Int` type for handling large numbers
- Ethereum event log structure and parsing
- SQL queries and prepared statements
- Database connection pooling
- Proper resource cleanup (`defer` statements)

**Expected output:**
- Database schema and connection setup
- USDT event parsing that handles big numbers correctly
- Basic CRUD operations for transfers

---

### Phase 5: Address Watching & Real-time Processing (1 hour)
**Learn:** Maps, sync.Map, WebSocket connections

**What to build:**
```go
// Goal: Watch specific addresses and process transfers in real-time
type AddressWatcher struct {
    addresses sync.Map // Thread-safe map
}

func (a *AddressWatcher) watchAddresses() {
    // WebSocket connection to Ethereum
    // Real-time event processing
    // Filter by watched addresses
}
```

**Teach me:**
- The `sync.Map` for concurrent access
- WebSocket connections in Go
- JSON streaming and unmarshaling
- Context package for cancellation
- Graceful shutdown patterns
- Memory management and preventing leaks

**Expected output:**
- Real-time address monitoring system
- WebSocket client that handles disconnections
- Thread-safe address management

---

### Phase 6: Multi-Chain Architecture (1.5 hours)
**Learn:** Interfaces, factory patterns, advanced concurrency

**What to build:**
```go
// Goal: Support multiple chains (Ethereum, BSC, Polygon, Arbitrum)
type ChainIndexer interface {
    Start(ctx context.Context) error
    ProcessBlocks(from, to uint64) error
    AddWatchedAddress(address string) error
}

type MultiChainManager struct {
    indexers map[string]ChainIndexer
}
```

**Teach me:**
- Interface-based design for multiple implementations
- Factory pattern for creating chain-specific clients
- Managing multiple goroutines with context
- Configuration for different chains
- Error aggregation from multiple sources
- Resource management across services

**Expected output:**
- Unified interface that works with all 4 chains
- Clean architecture that's easy to extend
- Proper error handling across chains

---

### Phase 7: Production Features & API (2 hours)
**Learn:** HTTP servers, middleware, testing, Docker

**What to build:**
```go
// Goal: REST API + WebSocket server + Docker deployment
func main() {
    // Start indexer
    // Start API server  
    // Handle graceful shutdown
}

// API endpoints:
// GET /api/transfers
// POST /api/addresses
// WebSocket /ws/transfers
```

**Teach me:**
- Building HTTP APIs in Go (using gorilla/mux or similar)
- WebSocket server implementation
- Middleware patterns (logging, CORS, etc.)
- Testing in Go (unit tests, table-driven tests)
- Docker containerization for Go apps
- Graceful shutdown and signal handling
- Basic monitoring and health checks

**Expected output:**
- Complete REST API with WebSocket support
- Docker deployment ready
- Test suite with good coverage
- Production-ready error handling and logging

---

## 🎓 Teaching Style Preferences

**For Each Phase:**
1. **Start with concepts:** Explain the Go concepts we'll learn
2. **Show simple examples:** Basic syntax before complex implementation  
3. **Build incrementally:** Add features step by step
4. **Explain design decisions:** Why we chose this approach
5. **Common gotchas:** What mistakes to avoid
6. **Best practices:** How experienced Go developers do it
7. **Testing:** How to test this component

**Code Style:**
- Add extensive comments explaining Go concepts
- Show both "simple" and "production" versions when helpful
- Include error messages that explain what went wrong
- Point out Go idioms and conventions
- Explain package organization decisions

## 🛠️ Environment Setup Help
Please also help me set up the development environment:

```bash
# What I need help with:
- Installing Go and setting up GOPATH/modules
- Recommended VS Code extensions for Go
- Setting up a local PostgreSQL for testing
- Docker setup for the final deployment
- Basic Makefile for common tasks
```

## 📋 Success Criteria for Each Phase

**Phase 1**: I understand basic Go syntax and can make HTTP requests  
**Phase 2**: I understand Go project structure and configuration  
**Phase 3**: I can write concurrent Go code with goroutines/channels  
**Phase 4**: I can work with databases and parse complex data structures  
**Phase 5**: I understand maps, WebSockets, and real-time processing  
**Phase 6**: I can design clean interfaces and manage multiple services  
**Phase 7**: I can build production-ready APIs and deploy with Docker  

## 🎯 Final Goal
By the end, I should have:
- A complete understanding of Go fundamentals
- A production-ready multi-chain USDT indexer
- Confidence to build other Go projects independently
- Understanding of Go best practices and idioms

## 📝 Additional Requests
- Explain the "why" behind Go design decisions
- Show me common debugging techniques
- Point out performance considerations
- Help me understand when to use different concurrency patterns
- Include code examples I can experiment with

**Start with Phase 1 and wait for my confirmation before moving to the next phase. I want to master each concept before moving forward.**