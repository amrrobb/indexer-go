// Package client provides blockchain RPC client implementations
// This demonstrates Go interfaces, methods, and clean architecture
package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"indexer-go/internal/config"
)

// RPCRequest represents a JSON-RPC request
// This struct will be reused across different RPC calls
type RPCRequest struct {
	JsonRPC string        `json:"jsonrpc"`
	Method  string        `json:"method"`
	Params  []interface{} `json:"params"`
	ID      int           `json:"id"`
}

// RPCResponse represents a JSON-RPC response
type RPCResponse struct {
	JsonRPC string      `json:"jsonrpc"`
	ID      int         `json:"id"`
	Result  interface{} `json:"result"`
	Error   *RPCError   `json:"error"`
}

// RPCError represents an RPC error
type RPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// Error implements the error interface for RPCError
// This demonstrates Go's interface implementation
func (e *RPCError) Error() string {
	return fmt.Sprintf("RPC error %d: %s", e.Code, e.Message)
}

// BlockchainClient defines the interface for blockchain interactions
// This is Go's way of defining "contracts" - what methods a client must have
// Interfaces in Go are implicit - any type that has these methods implements this interface
type BlockchainClient interface {
	// GetLatestBlockNumber gets the current block number
	GetLatestBlockNumber(ctx context.Context) (string, error)

	// GetBlockByNumber gets block details by number
	GetBlockByNumber(ctx context.Context, blockNumber string, includeTxs bool) (interface{}, error)

	// GetTransactionReceipt gets transaction receipt
	GetTransactionReceipt(ctx context.Context, txHash string) (interface{}, error)

	// GetLogs gets event logs for a specific contract
	GetLogs(ctx context.Context, fromBlock, toBlock string, contractAddress string, topics []string) (interface{}, error)

	// GetChainID gets the chain ID
	GetChainID(ctx context.Context) (string, error)

	// Health check
	IsHealthy(ctx context.Context) bool
}

// EthereumClient implements BlockchainClient for Ethereum-compatible chains
// This demonstrates struct-based "classes" in Go
type EthereumClient struct {
	config     *config.ChainConfig // Configuration for this chain
	httpClient *http.Client        // HTTP client for making requests
	requestID  int                 // Counter for request IDs
}

// NewEthereumClient creates a new Ethereum client
// This is Go's constructor pattern
func NewEthereumClient(chainConfig *config.ChainConfig) *EthereumClient {
	return &EthereumClient{
		config: chainConfig,
		httpClient: &http.Client{
			Timeout: chainConfig.Timeout,
		},
		requestID: 1,
	}
}

// GetLatestBlockNumber implements BlockchainClient interface
// Notice: func (e *EthereumClient) - this is a METHOD on EthereumClient
func (e *EthereumClient) GetLatestBlockNumber(ctx context.Context) (string, error) {
	request := RPCRequest{
		JsonRPC: "2.0",
		Method:  "eth_blockNumber",
		Params:  []interface{}{},
		ID:      e.getNextRequestID(),
	}

	response, err := e.makeRPCCall(ctx, request)
	if err != nil {
		return "", fmt.Errorf("failed to get latest block number: %w", err)
	}

	if response.Error != nil {
		return "", response.Error
	}

	// Type assertion with error checking
	if blockNumber, ok := response.Result.(string); ok {
		return blockNumber, nil
	}

	return "", fmt.Errorf("unexpected response type: %T", response.Result)
}

// GetBlockByNumber implements BlockchainClient interface
func (e *EthereumClient) GetBlockByNumber(ctx context.Context, blockNumber string, includeTxs bool) (interface{}, error) {
	request := RPCRequest{
		JsonRPC: "2.0",
		Method:  "eth_getBlockByNumber",
		Params:  []interface{}{blockNumber, includeTxs},
		ID:      e.getNextRequestID(),
	}

	response, err := e.makeRPCCall(ctx, request)
	if err != nil {
		return nil, fmt.Errorf("failed to get block by number: %w", err)
	}

	if response.Error != nil {
		return nil, response.Error
	}

	return response.Result, nil
}

// GetTransactionReceipt implements BlockchainClient interface
func (e *EthereumClient) GetTransactionReceipt(ctx context.Context, txHash string) (interface{}, error) {
	request := RPCRequest{
		JsonRPC: "2.0",
		Method:  "eth_getTransactionReceipt",
		Params:  []interface{}{txHash},
		ID:      e.getNextRequestID(),
	}

	response, err := e.makeRPCCall(ctx, request)
	if err != nil {
		return nil, fmt.Errorf("failed to get transaction receipt: %w", err)
	}

	if response.Error != nil {
		return nil, response.Error
	}

	return response.Result, nil
}

// GetLogs implements BlockchainClient interface
func (e *EthereumClient) GetLogs(ctx context.Context, fromBlock, toBlock string, contractAddress string, topics []string) (interface{}, error) {
	// Build filter object for eth_getLogs
	filter := map[string]interface{}{
		"fromBlock": fromBlock,
		"toBlock":   toBlock,
		"address":   contractAddress,
	}

	// Add topics if provided
	if len(topics) > 0 {
		filter["topics"] = topics
	}

	request := RPCRequest{
		JsonRPC: "2.0",
		Method:  "eth_getLogs",
		Params:  []interface{}{filter},
		ID:      e.getNextRequestID(),
	}

	response, err := e.makeRPCCall(ctx, request)
	if err != nil {
		return nil, fmt.Errorf("failed to get logs: %w", err)
	}

	if response.Error != nil {
		return nil, response.Error
	}

	return response.Result, nil
}

// GetChainID implements BlockchainClient interface
func (e *EthereumClient) GetChainID(ctx context.Context) (string, error) {
	request := RPCRequest{
		JsonRPC: "2.0",
		Method:  "eth_chainId",
		Params:  []interface{}{},
		ID:      e.getNextRequestID(),
	}

	response, err := e.makeRPCCall(ctx, request)
	if err != nil {
		return "", fmt.Errorf("failed to get chain ID: %w", err)
	}

	if response.Error != nil {
		return "", response.Error
	}

	if chainID, ok := response.Result.(string); ok {
		return chainID, nil
	}

	return "", fmt.Errorf("unexpected response type: %T", response.Result)
}

// IsHealthy implements BlockchainClient interface
func (e *EthereumClient) IsHealthy(ctx context.Context) bool {
	// Simple health check - try to get latest block number
	_, err := e.GetLatestBlockNumber(ctx)
	return err == nil
}

// GetConfig returns the chain configuration
// This is an additional method specific to EthereumClient
func (e *EthereumClient) GetConfig() *config.ChainConfig {
	return e.config
}

// makeRPCCall is a private method that handles the actual HTTP request
// Notice the lowercase method name - this makes it private (only accessible within this package)
func (e *EthereumClient) makeRPCCall(ctx context.Context, request RPCRequest) (*RPCResponse, error) {
	// Convert request to JSON
	requestBody, err := json.Marshal(request)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	// Create HTTP request with context (for cancellation)
	httpReq, err := http.NewRequestWithContext(ctx, "POST", e.config.RPCURL, bytes.NewBuffer(requestBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create HTTP request: %w", err)
	}

	// Set headers
	httpReq.Header.Set("Content-Type", "application/json")

	// Make the request with retry logic
	var response *RPCResponse
	var lastErr error

	for attempt := 0; attempt < e.config.MaxRetries; attempt++ {
		if attempt > 0 {
			// Wait before retry
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(time.Duration(attempt) * time.Second):
			}
		}

		response, lastErr = e.doHTTPRequest(httpReq)
		if lastErr == nil {
			return response, nil
		}

		// Log retry attempt (in real code, you'd use a proper logger)
		fmt.Printf("RPC call failed (attempt %d/%d): %v\n", attempt+1, e.config.MaxRetries, lastErr)
	}

	return nil, fmt.Errorf("RPC call failed after %d attempts: %w", e.config.MaxRetries, lastErr)
}

// doHTTPRequest performs a single HTTP request
func (e *EthereumClient) doHTTPRequest(req *http.Request) (*RPCResponse, error) {
	resp, err := e.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	// Read response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	// Check HTTP status
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP error: %d %s, body: %s", resp.StatusCode, resp.Status, string(body))
	}

	// Parse JSON response
	var rpcResponse RPCResponse
	if err := json.Unmarshal(body, &rpcResponse); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return &rpcResponse, nil
}

// getNextRequestID generates a unique request ID
// This demonstrates encapsulation - managing internal state
func (e *EthereumClient) getNextRequestID() int {
	e.requestID++
	return e.requestID
}

/*
🔍 KEY GO CONCEPTS DEMONSTRATED:

1. **Interfaces**:
   - BlockchainClient interface defines "what a blockchain client must do"
   - No explicit "implements" keyword - interfaces are satisfied implicitly
   - Any type with these methods automatically implements the interface

2. **Methods on Structs**:
   - func (e *EthereumClient) MethodName() - method belongs to EthereumClient
   - Receiver: (e *EthereumClient) vs (e EthereumClient) - pointer vs value receiver

3. **Package-level Access Control**:
   - Uppercase names: Public (exported) - GetLatestBlockNumber
   - Lowercase names: Private (unexported) - makeRPCCall

4. **Constructor Pattern**:
   - NewEthereumClient() function creates and initializes struct
   - Returns pointer to struct: *EthereumClient

5. **Context Usage**:
   - context.Context for cancellation and timeouts
   - http.NewRequestWithContext() for HTTP requests with context

6. **Error Interface**:
   - RPCError implements error interface with Error() method
   - This makes RPCError usable anywhere error is expected

7. **Interface Satisfaction**:
   - EthereumClient satisfies BlockchainClient interface
   - Can be used anywhere BlockchainClient is expected

8. **Retry Logic**:
   - Demonstrates robust error handling with retries
   - Uses time.After() for delays between retries

9. **HTTP Client Reuse**:
   - httpClient field reuses connection pooling
   - Timeout configuration from chain config

10. **Type Assertions**:
    - response.Result.(string) - assert interface{} is string
    - ok variable checks if assertion succeeded
*/