// Package declaration - every Go file starts with this
// 'main' is special - it tells Go this is an executable program, not a library
package main

// Import statement - bringing in external packages we need
// These are from Go's standard library - no need to download anything
import (
	"bytes"        // for creating byte buffers
	"encoding/json" // for parsing JSON responses
	"fmt"          // for printing output (formatted I/O)
	"io"           // for reading HTTP response bodies
	"log"          // for logging errors and info
	"net/http"     // for making HTTP requests
	"os"           // for environment variables
)

// Structs in Go - these define the shape of our data
// JSON struct tags tell Go how to map JSON fields to struct fields
// This represents an Ethereum JSON-RPC request
type EthereumRPCRequest struct {
	JsonRPC string        `json:"jsonrpc"` // Always "2.0" for JSON-RPC
	Method  string        `json:"method"`  // The RPC method we want to call
	Params  []interface{} `json:"params"`  // Parameters for the method
	ID      int           `json:"id"`      // Request ID for matching responses
}

// This represents the response we get back from Ethereum
type EthereumRPCResponse struct {
	JsonRPC string      `json:"jsonrpc"`
	ID      int         `json:"id"`
	Result  interface{} `json:"result"` // interface{} means "any type"
	Error   *RPCError   `json:"error"`  // Pointer (*) means this can be nil
}

// Error structure for RPC errors
type RPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// main function - the entry point of our program
func main() {
	fmt.Println("🚀 EVM USDT Indexer - Phase 1: Ethereum Connection")

	// Default RPC URL (you can override with environment variable)
	rpcURL := "https://eth.llamarpc.com"

	// Try to get RPC URL from environment
	if envRPC := getEnvOrDefault("ETHEREUM_RPC_URL", ""); envRPC != "" {
		rpcURL = envRPC
		fmt.Printf("Using custom RPC: %s\n", rpcURL)
	} else {
		fmt.Printf("Using default RPC: %s\n", rpcURL)
	}

	// Get the latest block number
	// This demonstrates function calls with multiple return values
	blockNumber, err := getLatestBlockNumber(rpcURL)
	if err != nil {
		// Go's explicit error handling - check every error!
		log.Fatal("Failed to get latest block number:", err)
	}

	// Success! Print the result
	fmt.Printf("✅ Successfully connected to Ethereum!\n")
	fmt.Printf("📦 Latest block number: %s\n", blockNumber)

	// Let's also get some block details
	blockDetails, err := getBlockByNumber(rpcURL, blockNumber)
	if err != nil {
		log.Printf("Warning: Failed to get block details: %v", err)
	} else {
		fmt.Printf("🔍 Block details: %s\n", blockDetails)
	}

	fmt.Println("✅ Phase 1 complete!")
}

// Helper function that gets environment variable or returns default
// This demonstrates Go's multiple return values pattern
func getEnvOrDefault(key, defaultValue string) string {
	// os.LookupEnv returns (value, exists) - two values!
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}

// Function that makes an RPC call to get latest block number
// Returns (result, error) - Go's standard error handling pattern
func getLatestBlockNumber(rpcURL string) (string, error) {
	// Create the JSON-RPC request
	request := EthereumRPCRequest{
		JsonRPC: "2.0",
		Method:  "eth_blockNumber", // Ethereum method to get latest block
		Params:  []interface{}{},   // No parameters needed
		ID:      1,
	}

	// Make the HTTP request and get the response
	response, err := makeRPCCall(rpcURL, request)
	if err != nil {
		// Wrap the error with context - good Go practice
		return "", fmt.Errorf("failed to make RPC call: %w", err)
	}

	// Check if there was an RPC error
	if response.Error != nil {
		return "", fmt.Errorf("RPC error: %s (code: %d)",
			response.Error.Message, response.Error.Code)
	}

	// Convert the result to string
	// Type assertion: result.(string) means "treat result as string"
	if blockNumber, ok := response.Result.(string); ok {
		return blockNumber, nil
	}

	return "", fmt.Errorf("unexpected response type: %T", response.Result)
}

// Function that gets block details by number
func getBlockByNumber(rpcURL, blockNumber string) (string, error) {
	request := EthereumRPCRequest{
		JsonRPC: "2.0",
		Method:  "eth_getBlockByNumber",
		Params:  []interface{}{blockNumber, false}, // false = don't include transactions
		ID:      2,
	}

	response, err := makeRPCCall(rpcURL, request)
	if err != nil {
		return "", fmt.Errorf("failed to get block details: %w", err)
	}

	if response.Error != nil {
		return "", fmt.Errorf("RPC error: %s", response.Error.Message)
	}

	// Convert result to JSON string for display
	resultBytes, err := json.MarshalIndent(response.Result, "", "  ")
	if err != nil {
		return "", fmt.Errorf("failed to marshal result: %w", err)
	}

	// Truncate if too long (just for display)
	result := string(resultBytes)
	if len(result) > 200 {
		result = result[:200] + "..."
	}

	return result, nil
}

// Generic function that makes any RPC call
// This demonstrates how to work with HTTP requests and JSON in Go
func makeRPCCall(rpcURL string, request EthereumRPCRequest) (*EthereumRPCResponse, error) {
	// Step 1: Convert our request struct to JSON
	requestBody, err := json.Marshal(request)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	// Step 2: Create HTTP POST request
	// bytes.NewBuffer creates an io.Reader from our JSON bytes
	httpReq, err := http.NewRequest("POST", rpcURL, bytes.NewBuffer(requestBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create HTTP request: %w", err)
	}

	// Step 3: Set required headers
	httpReq.Header.Set("Content-Type", "application/json")

	// Step 4: Make the HTTP request
	// http.DefaultClient is Go's default HTTP client
	client := &http.Client{}
	httpResp, err := client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to make HTTP request: %w", err)
	}
	// defer ensures this runs when the function exits
	// This is Go's way of ensuring cleanup happens
	defer httpResp.Body.Close()

	// Step 5: Read the response body
	responseBody, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	// Step 6: Check HTTP status code
	if httpResp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP error: %d %s, body: %s",
			httpResp.StatusCode, httpResp.Status, string(responseBody))
	}

	// Step 7: Parse JSON response into our struct
	var response EthereumRPCResponse
	err = json.Unmarshal(responseBody, &response)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return &response, nil
}


// Key Go Concepts Demonstrated in this version:
// 1. Structs with JSON tags for API communication
// 2. HTTP requests with net/http package
// 3. JSON marshaling/unmarshaling with encoding/json
// 4. Multiple return values for error handling
// 5. Error wrapping with fmt.Errorf and %w verb
// 6. Type assertions (result.(string))
// 7. Pointers (*RPCError) and nil checks
// 8. defer statements for cleanup
// 9. Byte buffers and io.Reader interface
// 10. The interface{} type for unknown JSON values