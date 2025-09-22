// Package config handles all configuration for our indexer
// This demonstrates Go package organization and struct-based configuration
package config

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

// ChainConfig represents configuration for a specific blockchain
// This struct demonstrates Go's approach to data modeling
type ChainConfig struct {
	Name        string        // Human-readable name
	ChainID     int           // Numeric chain identifier
	RPCURL      string        // RPC endpoint URL
	USDTAddress string        // USDT contract address on this chain
	Timeout     time.Duration // Request timeout
	MaxRetries  int           // Maximum retry attempts
}

// Config represents our complete application configuration
// This demonstrates struct composition and nested structs
type Config struct {
	// Server configuration
	Port int    `json:"port"`
	Host string `json:"host"`

	// Database configuration (for future phases)
	DatabaseURL string `json:"database_url"`

	// Supported chains - map demonstrates Go's built-in data structures
	Chains map[string]*ChainConfig `json:"chains"`

	// Global settings
	LogLevel string `json:"log_level"`
	Debug    bool   `json:"debug"`
}

// NewConfig creates a new configuration with sensible defaults
// This demonstrates Go's constructor pattern (no classes, just functions)
func NewConfig() *Config {
	return &Config{
		Port:        8080,
		Host:        "localhost",
		DatabaseURL: "", // Will be set from environment
		LogLevel:    "info",
		Debug:       false,
		Chains:      make(map[string]*ChainConfig), // Initialize empty map
	}
}

// LoadFromEnv populates configuration from environment variables
// This demonstrates Go's explicit approach to configuration
func (c *Config) LoadFromEnv() error {
	// Load .env file if it exists (ignore errors - .env is optional)
	_ = godotenv.Load()
	// Load basic server config
	if port := os.Getenv("PORT"); port != "" {
		// strconv.Atoi converts string to int
		// Notice the multiple return values (value, error)
		if p, err := strconv.Atoi(port); err == nil {
			c.Port = p
		} else {
			// Error wrapping - providing context about what failed
			return fmt.Errorf("invalid PORT value '%s': %w", port, err)
		}
	}

	if host := os.Getenv("HOST"); host != "" {
		c.Host = host
	}

	if dbURL := os.Getenv("DATABASE_URL"); dbURL != "" {
		c.DatabaseURL = dbURL
	}

	if logLevel := os.Getenv("LOG_LEVEL"); logLevel != "" {
		c.LogLevel = logLevel
	}

	if debug := os.Getenv("DEBUG"); debug == "true" {
		c.Debug = true
	}

	// Load chain configurations
	err := c.loadChainConfigs()
	if err != nil {
		return fmt.Errorf("failed to load chain configs: %w", err)
	}

	return nil
}

// loadChainConfigs sets up our supported blockchain configurations
// This demonstrates working with maps and pointers
func (c *Config) loadChainConfigs() error {
	// Ethereum Mainnet
	ethereum := &ChainConfig{
		Name:        "Ethereum",
		ChainID:     1,
		RPCURL:      getEnvOrDefault("ETHEREUM_RPC_URL", "https://eth.llamarpc.com"),
		USDTAddress: "0xdAC17F958D2ee523a2206206994597C13D831ec7", // Real USDT address
		Timeout:     30 * time.Second,
		MaxRetries:  3,
	}

	// Binance Smart Chain
	bsc := &ChainConfig{
		Name:        "Binance Smart Chain",
		ChainID:     56,
		RPCURL:      getEnvOrDefault("BSC_RPC_URL", "https://bsc-dataseed1.binance.org"),
		USDTAddress: "0x55d398326f99059fF775485246999027B3197955", // Real BSC USDT
		Timeout:     30 * time.Second,
		MaxRetries:  3,
	}

	// Polygon
	polygon := &ChainConfig{
		Name:        "Polygon",
		ChainID:     137,
		RPCURL:      getEnvOrDefault("POLYGON_RPC_URL", "https://polygon-rpc.com"),
		USDTAddress: "0xc2132D05D31c914a87C6611C10748AEb04B58e8F", // Real Polygon USDT
		Timeout:     30 * time.Second,
		MaxRetries:  3,
	}

	// Arbitrum One
	arbitrum := &ChainConfig{
		Name:        "Arbitrum One",
		ChainID:     42161,
		RPCURL:      getEnvOrDefault("ARBITRUM_RPC_URL", "https://arb1.arbitrum.io/rpc"),
		USDTAddress: "0xFd086bC7CD5C481DCC9C85ebE478A1C0b69FCbb9", // Real Arbitrum USDT
		Timeout:     30 * time.Second,
		MaxRetries:  3,
	}

	// Add chains to our map
	// This demonstrates Go's map operations
	c.Chains["ethereum"] = ethereum
	c.Chains["bsc"] = bsc
	c.Chains["polygon"] = polygon
	c.Chains["arbitrum"] = arbitrum

	return nil
}

// GetChain retrieves configuration for a specific chain
// This demonstrates method definition and error handling patterns
func (c *Config) GetChain(chainName string) (*ChainConfig, error) {
	// Check if chain exists in our map
	chain, exists := c.Chains[chainName]
	if !exists {
		// Return a custom error with context
		return nil, fmt.Errorf("unsupported chain: %s", chainName)
	}

	return chain, nil
}

// ListChains returns all available chain names
// This demonstrates working with map keys and slices
func (c *Config) ListChains() []string {
	chains := make([]string, 0, len(c.Chains)) // Pre-allocate slice

	// Iterate over map keys
	for chainName := range c.Chains {
		chains = append(chains, chainName)
	}

	return chains
}

// Validate checks if the configuration is valid
// This demonstrates validation patterns in Go
func (c *Config) Validate() error {
	if c.Port <= 0 || c.Port > 65535 {
		return fmt.Errorf("invalid port: %d (must be 1-65535)", c.Port)
	}

	if c.Host == "" {
		return fmt.Errorf("host cannot be empty")
	}

	// Validate each chain configuration
	for name, chain := range c.Chains {
		if err := validateChainConfig(name, chain); err != nil {
			return fmt.Errorf("invalid config for chain %s: %w", name, err)
		}
	}

	return nil
}

// validateChainConfig validates a single chain's configuration
// This demonstrates helper functions and detailed validation
func validateChainConfig(name string, chain *ChainConfig) error {
	if chain == nil {
		return fmt.Errorf("chain config is nil")
	}

	if chain.Name == "" {
		return fmt.Errorf("chain name cannot be empty")
	}

	if chain.RPCURL == "" {
		return fmt.Errorf("RPC URL cannot be empty")
	}

	if chain.USDTAddress == "" {
		return fmt.Errorf("USDT address cannot be empty")
	}

	if chain.Timeout <= 0 {
		return fmt.Errorf("timeout must be positive")
	}

	if chain.MaxRetries < 0 {
		return fmt.Errorf("max retries cannot be negative")
	}

	return nil
}

// Helper function for environment variables with defaults
// This demonstrates Go's preference for explicit helper functions
func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

/*
🔍 KEY GO CONCEPTS DEMONSTRATED:

1. **Package Declaration**: package config (this file's namespace)

2. **Struct Definitions**:
   - ChainConfig: Configuration for one blockchain
   - Config: Main application configuration

3. **Constructor Pattern**:
   - NewConfig() *Config (Go doesn't have classes, uses functions)

4. **Methods on Structs**:
   - func (c *Config) LoadFromEnv() (like instance methods)
   - Receiver: (c *Config) means "this method belongs to Config"

5. **Maps**:
   - map[string]*ChainConfig (key: string, value: pointer to ChainConfig)
   - make(map[string]*ChainConfig) (create empty map)

6. **Error Handling**:
   - Multiple return values: (value, error)
   - Error wrapping: fmt.Errorf("context: %w", err)

7. **Environment Variables**:
   - os.Getenv() for reading environment variables
   - Default values with helper functions

8. **Validation Patterns**:
   - Validate() method for struct validation
   - Detailed error messages with context

9. **Time Handling**:
   - time.Duration for timeouts
   - time.Second constants

10. **Real-world Data**:
    - Actual USDT contract addresses for different chains
    - Realistic RPC URLs and chain IDs
*/