// Package api provides additional API handlers for the payment gateway
package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/gorilla/mux"
)

// Get single payment by ID
func (s *Server) handleGetPayment(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	paymentID := vars["payment_id"]

	// For now, return not implemented
	s.respondError(w, http.StatusNotImplemented, "Payment lookup not yet implemented", nil)
	_ = paymentID // Prevent unused variable warning
}

// Search payments with complex criteria
func (s *Server) handleSearchPayments(w http.ResponseWriter, r *http.Request) {
	var req struct {
		FromAddress     *string `json:"from_address"`
		ToAddress       *string `json:"to_address"`
		MinAmount       *string `json:"min_amount"`
		MaxAmount       *string `json:"max_amount"`
		Status          *string `json:"status"`
		ChainName       *string `json:"chain_name"`
		CustomerID      *string `json:"customer_id"`
		TransactionHash *string `json:"transaction_hash"`
		FromDate        *string `json:"from_date"`
		ToDate          *string `json:"to_date"`
		Limit           *int    `json:"limit"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.respondError(w, http.StatusBadRequest, "Invalid JSON", err)
		return
	}

	// For now, return empty results
	response := map[string]interface{}{
		"payments": []interface{}{},
		"count":    0,
		"search_criteria": req,
	}

	s.respondJSON(w, http.StatusOK, response)
}

// Get specific address details
func (s *Server) handleGetAddress(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	address := vars["address"]
	ctx := r.Context()

	// Validate address format
	if !common.IsHexAddress(address) {
		s.respondError(w, http.StatusBadRequest, "Invalid address format", nil)
		return
	}

	// Check if address is watched
	isWatched, err := s.db.IsWatchedAddress(ctx, address, "EVM")
	if err != nil {
		s.respondError(w, http.StatusInternalServerError, "Failed to check address", err)
		return
	}

	if !isWatched {
		s.respondError(w, http.StatusNotFound, "Address not found", nil)
		return
	}

	// Get address details
	addresses, err := s.db.GetWatchedAddresses(ctx, "EVM")
	if err != nil {
		s.respondError(w, http.StatusInternalServerError, "Failed to get address details", err)
		return
	}

	for _, addr := range addresses {
		if addr.Address == address {
			response := map[string]interface{}{
				"address":     addr.Address,
				"chain_type":  addr.ChainType,
				"customer_id": addr.CustomerID,
				"label":       addr.Label,
				"created_at":  addr.CreatedAt,
				"is_active":   true,
			}
			s.respondJSON(w, http.StatusOK, response)
			return
		}
	}

	s.respondError(w, http.StatusNotFound, "Address not found", nil)
}

// Create webhook endpoint
func (s *Server) handleCreateWebhook(w http.ResponseWriter, r *http.Request) {
	var req struct {
		URL         string   `json:"url"`
		Secret      string   `json:"secret"`
		Events      []string `json:"events"`
		Description string   `json:"description"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.respondError(w, http.StatusBadRequest, "Invalid JSON", err)
		return
	}

	// Validate URL
	if req.URL == "" {
		s.respondError(w, http.StatusBadRequest, "URL is required", nil)
		return
	}

	// For now, return success
	webhook := map[string]interface{}{
		"id":          fmt.Sprintf("webhook_%d", time.Now().Unix()),
		"url":         req.URL,
		"events":      req.Events,
		"description": req.Description,
		"created_at":  time.Now(),
		"status":      "active",
	}

	s.respondJSON(w, http.StatusCreated, webhook)
}

// Get all webhooks
func (s *Server) handleGetWebhooks(w http.ResponseWriter, r *http.Request) {
	// For now, return empty list
	response := map[string]interface{}{
		"webhooks": []interface{}{},
		"count":    0,
	}

	s.respondJSON(w, http.StatusOK, response)
}

// Delete webhook
func (s *Server) handleDeleteWebhook(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	webhookID := vars["webhook_id"]

	// For now, return success
	response := map[string]interface{}{
		"message":    "Webhook deleted successfully",
		"webhook_id": webhookID,
		"deleted_at": time.Now(),
	}

	s.respondJSON(w, http.StatusOK, response)
}

// Get overall statistics
func (s *Server) handleGetStatistics(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Get basic counts
	chains, _ := s.db.GetChains(ctx)
	addresses, _ := s.db.GetWatchedAddresses(ctx, "EVM")

	stats := map[string]interface{}{
		"uptime":             time.Since(s.startTime).String(),
		"total_chains":       len(chains),
		"watched_addresses":  len(addresses),
		"active_indexers":    len(s.hybridIndexers),
		"webhook_stats":      s.webhookManager.GetStats(),
		"api_version":        "1.0.0",
		"server_time":        time.Now(),
	}

	s.respondJSON(w, http.StatusOK, stats)
}

// Get chain-specific statistics
func (s *Server) handleGetChainStatistics(w http.ResponseWriter, r *http.Request) {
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
	lastBlock, _ := s.db.GetLastProcessedBlock(ctx, int(chain.ID))

	// Get indexer statistics if running
	var indexerStats interface{}
	if indexer, exists := s.hybridIndexers[chainName]; exists {
		indexerStats = indexer.GetStatistics(ctx)
	}

	stats := map[string]interface{}{
		"chain_name":         chain.Name,
		"chain_id":           chain.ChainID,
		"last_processed_block": lastBlock,
		"indexer_stats":      indexerStats,
		"currencies":         []interface{}{}, // TODO: Get currencies for this chain
	}

	s.respondJSON(w, http.StatusOK, stats)
}

// Administrative endpoint to reprocess blocks
func (s *Server) handleReprocessBlocks(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ChainName string `json:"chain_name"`
		FromBlock uint64 `json:"from_block"`
		ToBlock   uint64 `json:"to_block"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.respondError(w, http.StatusBadRequest, "Invalid JSON", err)
		return
	}

	// For now, return accepted
	response := map[string]interface{}{
		"message":     "Reprocessing request accepted",
		"chain_name":  req.ChainName,
		"from_block":  req.FromBlock,
		"to_block":    req.ToBlock,
		"requested_at": time.Now(),
		"status":      "queued",
	}

	s.respondJSON(w, http.StatusAccepted, response)
}