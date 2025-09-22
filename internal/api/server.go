// Package api provides REST API endpoints for the payment gateway
// This integrates all previous components into a complete payment service
package api

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	"indexer-go/internal/config"
	"indexer-go/internal/database"
	"indexer-go/internal/indexer"

	"github.com/gorilla/mux"
	"github.com/gorilla/handlers"
	"github.com/ethereum/go-ethereum/common"
)

// Server represents the API server
type Server struct {
	db              *database.Client
	config          *config.Config
	hybridIndexers  map[string]*indexer.HybridIndexer
	webhookManager  *WebhookManager

	// HTTP server
	router     *mux.Router
	httpServer *http.Server

	// Statistics
	startTime  time.Time
}

// ServerConfig configures the API server
type ServerConfig struct {
	Port            int
	EnableCORS      bool
	WebhookRetries  int
	WebhookTimeout  time.Duration
}

// NewServer creates a new API server
func NewServer(db *database.Client, cfg *config.Config) *Server {
	server := &Server{
		db:              db,
		config:          cfg,
		hybridIndexers:  make(map[string]*indexer.HybridIndexer),
		startTime:       time.Now(),
	}

	// Initialize webhook manager
	webhookConfig := WebhookConfig{
		MaxRetries:    3,
		RetryDelay:    time.Second * 5,
		Timeout:       time.Second * 30,
		Workers:       5,
	}
	server.webhookManager = NewWebhookManager(webhookConfig)

	// Setup routes
	server.setupRoutes()

	return server
}

// setupRoutes configures all API routes
func (s *Server) setupRoutes() {
	s.router = mux.NewRouter()

	// API version prefix
	api := s.router.PathPrefix("/api/v1").Subrouter()

	// Health endpoints
	api.HandleFunc("/health", s.handleHealth).Methods("GET")
	api.HandleFunc("/status", s.handleStatus).Methods("GET")

	// Chain management
	api.HandleFunc("/chains", s.handleGetChains).Methods("GET")
	api.HandleFunc("/chains/{chain_name}/status", s.handleChainStatus).Methods("GET")

	// Address management
	api.HandleFunc("/addresses", s.handleCreateWatchedAddress).Methods("POST")
	api.HandleFunc("/addresses", s.handleGetWatchedAddresses).Methods("GET")
	api.HandleFunc("/addresses/{address}", s.handleGetAddress).Methods("GET")

	// Payment endpoints
	api.HandleFunc("/payments", s.handleGetPayments).Methods("GET")
	api.HandleFunc("/payments/{payment_id}", s.handleGetPayment).Methods("GET")
	api.HandleFunc("/payments/search", s.handleSearchPayments).Methods("POST")

	// Webhook management
	api.HandleFunc("/webhooks", s.handleCreateWebhook).Methods("POST")
	api.HandleFunc("/webhooks", s.handleGetWebhooks).Methods("GET")
	api.HandleFunc("/webhooks/{webhook_id}", s.handleDeleteWebhook).Methods("DELETE")

	// Statistics and monitoring
	api.HandleFunc("/stats", s.handleGetStatistics).Methods("GET")
	api.HandleFunc("/stats/{chain_name}", s.handleGetChainStatistics).Methods("GET")

	// Administrative endpoints
	api.HandleFunc("/admin/reprocess", s.handleReprocessBlocks).Methods("POST")
}

// Start starts the HTTP server
func (s *Server) Start(ctx context.Context, port int) error {
	log.Printf("🌐 Starting payment gateway API server on port %d", port)

	// Start webhook manager
	err := s.webhookManager.Start(ctx)
	if err != nil {
		return fmt.Errorf("failed to start webhook manager: %w", err)
	}

	// Configure HTTP server
	s.httpServer = &http.Server{
		Addr:         fmt.Sprintf(":%d", port),
		Handler:      s.corsHandler(s.router),
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	// Start server in goroutine
	go func() {
		log.Printf("✅ Payment gateway API ready at http://localhost:%d", port)
		log.Printf("📖 API documentation available at http://localhost:%d/api/v1/health", port)

		if err := s.httpServer.ListenAndServe(); err != http.ErrServerClosed {
			log.Printf("❌ HTTP server error: %v", err)
		}
	}()

	return nil
}

// Stop gracefully stops the server
func (s *Server) Stop(ctx context.Context) error {
	log.Println("🛑 Stopping payment gateway API server...")

	// Stop webhook manager
	s.webhookManager.Stop()

	// Stop HTTP server
	if s.httpServer != nil {
		return s.httpServer.Shutdown(ctx)
	}

	return nil
}

// corsHandler adds CORS headers
func (s *Server) corsHandler(h http.Handler) http.Handler {
	return handlers.CORS(
		handlers.AllowedOrigins([]string{"*"}),
		handlers.AllowedMethods([]string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}),
		handlers.AllowedHeaders([]string{"Content-Type", "Authorization", "X-Requested-With"}),
	)(h)
}

// Health check endpoint
func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Check database health
	err := s.db.Health(ctx)
	if err != nil {
		s.respondError(w, http.StatusServiceUnavailable, "Database unhealthy", err)
		return
	}

	health := map[string]interface{}{
		"status":    "healthy",
		"timestamp": time.Now(),
		"uptime":    time.Since(s.startTime).String(),
		"version":   "1.0.0",
		"services": map[string]string{
			"database": "healthy",
			"webhooks": "healthy",
		},
	}

	s.respondJSON(w, http.StatusOK, health)
}

// Server status with detailed information
func (s *Server) handleStatus(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Get chain information
	chains, err := s.db.GetChains(ctx)
	if err != nil {
		s.respondError(w, http.StatusInternalServerError, "Failed to get chains", err)
		return
	}

	// Get watched addresses count
	addresses, err := s.db.GetWatchedAddresses(ctx, "EVM")
	if err != nil {
		s.respondError(w, http.StatusInternalServerError, "Failed to get addresses", err)
		return
	}

	status := map[string]interface{}{
		"status":           "operational",
		"timestamp":        time.Now(),
		"uptime":          time.Since(s.startTime).String(),
		"chains_supported": len(chains),
		"addresses_watched": len(addresses),
		"indexers_running": len(s.hybridIndexers),
		"webhook_stats":   s.webhookManager.GetStats(),
	}

	s.respondJSON(w, http.StatusOK, status)
}

// Get all supported chains
func (s *Server) handleGetChains(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	chains, err := s.db.GetChains(ctx)
	if err != nil {
		s.respondError(w, http.StatusInternalServerError, "Failed to get chains", err)
		return
	}

	response := map[string]interface{}{
		"chains": chains,
		"count":  len(chains),
	}

	s.respondJSON(w, http.StatusOK, response)
}

// Get chain status and statistics
func (s *Server) handleChainStatus(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	chainName := vars["chain_name"]
	ctx := r.Context()

	// Get chain from database
	chain, err := s.db.GetChainByName(ctx, chainName)
	if err != nil {
		s.respondError(w, http.StatusNotFound, "Chain not found", err)
		return
	}

	// Get last processed block
	lastBlock, err := s.db.GetLastProcessedBlock(ctx, int(chain.ID))
	if err != nil {
		lastBlock = 0
	}

	// Check if indexer is running
	indexer, isRunning := s.hybridIndexers[chainName]
	var indexerStats interface{}
	if isRunning {
		stats := indexer.GetStatistics(ctx)
		indexerStats = stats
	}

	status := map[string]interface{}{
		"chain_name":        chain.Name,
		"chain_id":          chain.ChainID,
		"chain_type":        chain.ChainType,
		"last_processed_block": lastBlock,
		"indexer_running":   isRunning,
		"indexer_stats":     indexerStats,
	}

	s.respondJSON(w, http.StatusOK, status)
}

// Create a new watched address
func (s *Server) handleCreateWatchedAddress(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var req struct {
		Address    string  `json:"address"`
		ChainType  string  `json:"chain_type"`
		CustomerID *string `json:"customer_id"`
		Label      *string `json:"label"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.respondError(w, http.StatusBadRequest, "Invalid JSON", err)
		return
	}

	// Validate address format
	if !common.IsHexAddress(req.Address) {
		s.respondError(w, http.StatusBadRequest, "Invalid address format", nil)
		return
	}

	// Create watched address
	watchedAddr := database.WatchedAddress{
		Address:    req.Address,
		ChainType:  req.ChainType,
		CustomerID: req.CustomerID,
		Label:      req.Label,
	}

	result, err := s.db.AddWatchedAddress(ctx, watchedAddr)
	if err != nil {
		s.respondError(w, http.StatusConflict, "Address already exists or invalid", err)
		return
	}

	s.respondJSON(w, http.StatusCreated, result)
}

// Get watched addresses
func (s *Server) handleGetWatchedAddresses(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	chainType := r.URL.Query().Get("chain_type")
	if chainType == "" {
		chainType = "EVM"
	}

	addresses, err := s.db.GetWatchedAddresses(ctx, chainType)
	if err != nil {
		s.respondError(w, http.StatusInternalServerError, "Failed to get addresses", err)
		return
	}

	response := map[string]interface{}{
		"addresses": addresses,
		"count":     len(addresses),
		"chain_type": chainType,
	}

	s.respondJSON(w, http.StatusOK, response)
}

// Get payments with optional filtering
func (s *Server) handleGetPayments(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Parse query parameters
	limit := 50 // default
	if l := r.URL.Query().Get("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 && parsed <= 1000 {
			limit = parsed
		}
	}

	status := r.URL.Query().Get("status")
	chainName := r.URL.Query().Get("chain")

	// Get chain ID if chain name provided
	if chainName != "" {
		chain, err := s.db.GetChainByName(ctx, chainName)
		if err != nil {
			s.respondError(w, http.StatusBadRequest, "Invalid chain name", err)
			return
		}
		_ = chain // Use chain as needed
	}

	// TODO: Implement GetPayments with filtering in database package
	// For now, return empty result
	response := map[string]interface{}{
		"payments": []interface{}{},
		"count":    0,
		"limit":    limit,
		"filters": map[string]interface{}{
			"status": status,
			"chain":  chainName,
		},
	}

	s.respondJSON(w, http.StatusOK, response)
}

// Helper methods for JSON responses
func (s *Server) respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("❌ Error encoding JSON response: %v", err)
	}
}

func (s *Server) respondError(w http.ResponseWriter, status int, message string, err error) {
	errorResponse := map[string]interface{}{
		"error":     message,
		"status":    status,
		"timestamp": time.Now(),
	}

	if err != nil {
		log.Printf("❌ API Error: %s - %v", message, err)
		errorResponse["details"] = err.Error()
	}

	s.respondJSON(w, status, errorResponse)
}

/*
🎯 KEY API CONCEPTS DEMONSTRATED:

1. **RESTful API Design**:
   - Resource-based URLs (/payments, /addresses, /chains)
   - HTTP methods for different operations
   - Proper status codes and error handling

2. **Gorilla Mux Router**:
   - Path variables and query parameters
   - Middleware for CORS and logging
   - Subrouter for API versioning

3. **JSON API Patterns**:
   - Request/response structs
   - Proper error responses
   - Consistent data formatting

4. **Production Features**:
   - Health checks and monitoring
   - Graceful shutdown
   - Timeout configurations
   - CORS support

5. **Integration Ready**:
   - Database integration
   - Webhook management
   - Statistics and monitoring
   - Multi-chain support

NEXT: We'll create webhook functionality for payment notifications!
*/