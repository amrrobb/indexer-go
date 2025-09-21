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
	"indexer-go/internal/errors"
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

// GetLatestBlockNumber implements BlockchainClient interface with professional error handling
func (e *EthereumClient) GetLatestBlockNumber(ctx context.Context) (string, error) {
	request := RPCRequest{
		JsonRPC: "2.0",
		Method:  "eth_blockNumber",
		Params:  []interface{}{},
		ID:      e.getNextRequestID(),
	}

	response, err := e.makeRPCCall(ctx, request)
	if err != nil {
		// Wrap the error with blockchain-specific context
		return "", errors.Wrap(err, errors.ErrCodeRPCError,
			fmt.Sprintf("failed to get latest block number from %s", e.config.Name))
	}

	if response.Error != nil {
		return "", errors.NewBlockchainError(
			errors.ErrCodeRPCError,
			fmt.Sprintf("RPC error getting latest block: %s", response.Error.Message),
			e.config.Name,
			"", // No specific block number
			response.Error,
		)
	}

	// Type assertion with proper error handling
	blockNumber, ok := response.Result.(string)
	if !ok {
		return "", errors.NewBlockchainError(
			errors.ErrCodeParseError,
			fmt.Sprintf("unexpected response type for block number: %T", response.Result),
			e.config.Name,
			"",
			nil,
		)
	}

	// Validate the block number format
	if blockNumber == "" || blockNumber == "0x" {
		return "", errors.NewBlockchainError(
			errors.ErrCodeInvalidBlockNumber,
			"received empty or invalid block number",
			e.config.Name,
			blockNumber,
			nil,
		)
	}

	return blockNumber, nil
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

// makeRPCCall handles HTTP requests with professional error handling and retry logic
func (e *EthereumClient) makeRPCCall(ctx context.Context, request RPCRequest) (*RPCResponse, error) {
	// Convert request to JSON
	requestBody, err := json.Marshal(request)
	if err != nil {
		return nil, errors.NewInternalError("failed to marshal RPC request", err)
	}

	// Create HTTP request with context
	httpReq, err := http.NewRequestWithContext(ctx, "POST", e.config.RPCURL, bytes.NewBuffer(requestBody))
	if err != nil {
		return nil, errors.NewNetworkError(
			errors.ErrCodeConnectionFailed,
			"failed to create HTTP request",
			e.config.RPCURL,
			0,
			err,
		)
	}

	// Set headers
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("User-Agent", "indexer-go/1.0")

	// Retry logic with exponential backoff
	var lastErr error
	for attempt := 1; attempt <= e.config.MaxRetries; attempt++ {
		// Check context cancellation before each attempt
		select {
		case <-ctx.Done():
			return nil, errors.NewNetworkError(
				errors.ErrCodeNetworkTimeout,
				"request cancelled",
				e.config.RPCURL,
				0,
				ctx.Err(),
			)
		default:
		}

		response, err := e.doHTTPRequest(httpReq)
		if err == nil {
			return response, nil
		}

		lastErr = err

		// Check if error is retryable
		if indexerErr, ok := err.(*errors.IndexerError); ok {
			if !indexerErr.IsRetryable() {
				// Non-retryable error, don't continue
				return nil, indexerErr
			}
		}

		// Wait before retry with exponential backoff
		if attempt < e.config.MaxRetries {
			backoff := time.Duration(attempt) * time.Second
			fmt.Printf("RPC call failed (attempt %d/%d), retrying in %v: %v\n",
				attempt, e.config.MaxRetries, backoff, err)

			select {
			case <-ctx.Done():
				return nil, errors.NewNetworkError(
					errors.ErrCodeNetworkTimeout,
					"request cancelled during retry",
					e.config.RPCURL,
					0,
					ctx.Err(),
				)
			case <-time.After(backoff):
			}
		}
	}

	// All retries exhausted
	return nil, errors.Wrap(lastErr, errors.ErrCodeRPCError,
		fmt.Sprintf("RPC call failed after %d attempts to %s", e.config.MaxRetries, e.config.Name))
}

// doHTTPRequest performs a single HTTP request with detailed error handling
func (e *EthereumClient) doHTTPRequest(req *http.Request) (*RPCResponse, error) {
	resp, err := e.httpClient.Do(req)
	if err != nil {
		// Categorize network errors
		return nil, errors.NewNetworkError(
			errors.ErrCodeConnectionFailed,
			"HTTP request failed",
			req.URL.String(),
			0,
			err,
		)
	}
	defer resp.Body.Close()

	// Read response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, errors.NewNetworkError(
			errors.ErrCodeConnectionFailed,
			"failed to read response body",
			req.URL.String(),
			resp.StatusCode,
			err,
		)
	}

	// Handle HTTP error status codes
	if resp.StatusCode != http.StatusOK {
		errorCode := e.categorizeHTTPError(resp.StatusCode)
		return nil, errors.NewNetworkError(
			errorCode,
			fmt.Sprintf("HTTP error: %s", resp.Status),
			req.URL.String(),
			resp.StatusCode,
			fmt.Errorf("response body: %s", string(body)),
		)
	}

	// Parse JSON response
	var rpcResponse RPCResponse
	if err := json.Unmarshal(body, &rpcResponse); err != nil {
		return nil, errors.NewBlockchainError(
			errors.ErrCodeParseError,
			"failed to parse RPC response JSON",
			e.config.Name,
			"",
			fmt.Errorf("invalid JSON: %s", string(body)),
		)
	}

	return &rpcResponse, nil
}

// categorizeHTTPError maps HTTP status codes to appropriate error codes
func (e *EthereumClient) categorizeHTTPError(statusCode int) errors.ErrorCode {
	switch {
	case statusCode == 429:
		return errors.ErrCodeRateLimited
	case statusCode >= 500:
		return errors.ErrCodeRPCError // Server errors are retryable
	case statusCode == 408:
		return errors.ErrCodeNetworkTimeout
	case statusCode >= 400:
		return errors.ErrCodeRPCError // Client errors are usually not retryable
	default:
		return errors.ErrCodeRPCError
	}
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