// Package errors defines domain-specific error types for the indexer
// This provides structured, actionable error information across the application
package errors

import (
	"fmt"
	"time"
)

// ErrorCode represents different categories of errors in our indexer
type ErrorCode string

const (
	// Configuration errors
	ErrCodeInvalidConfig   ErrorCode = "INVALID_CONFIG"
	ErrCodeMissingConfig   ErrorCode = "MISSING_CONFIG"
	ErrCodeUnsupportedChain ErrorCode = "UNSUPPORTED_CHAIN"

	// Network/RPC errors
	ErrCodeNetworkTimeout  ErrorCode = "NETWORK_TIMEOUT"
	ErrCodeRPCError       ErrorCode = "RPC_ERROR"
	ErrCodeConnectionFailed ErrorCode = "CONNECTION_FAILED"
	ErrCodeRateLimited     ErrorCode = "RATE_LIMITED"

	// Blockchain errors
	ErrCodeBlockNotFound    ErrorCode = "BLOCK_NOT_FOUND"
	ErrCodeInvalidBlockNumber ErrorCode = "INVALID_BLOCK_NUMBER"
	ErrCodeChainMismatch    ErrorCode = "CHAIN_MISMATCH"

	// Data processing errors
	ErrCodeParseError      ErrorCode = "PARSE_ERROR"
	ErrCodeValidationError ErrorCode = "VALIDATION_ERROR"
	ErrCodeInvalidAddress  ErrorCode = "INVALID_ADDRESS"

	// System errors
	ErrCodeDatabaseError   ErrorCode = "DATABASE_ERROR"
	ErrCodeInternalError   ErrorCode = "INTERNAL_ERROR"
)

// IndexerError is our base error type that provides rich context
type IndexerError struct {
	Code      ErrorCode              `json:"code"`
	Message   string                 `json:"message"`
	Details   map[string]interface{} `json:"details,omitempty"`
	Timestamp time.Time              `json:"timestamp"`
	Cause     error                  `json:"-"` // Original error (not serialized)
}

func (e *IndexerError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("[%s] %s: %v", e.Code, e.Message, e.Cause)
	}
	return fmt.Sprintf("[%s] %s", e.Code, e.Message)
}

func (e *IndexerError) Unwrap() error {
	return e.Cause
}

// IsTemporary indicates if this error might succeed if retried
func (e *IndexerError) IsTemporary() bool {
	switch e.Code {
	case ErrCodeNetworkTimeout, ErrCodeConnectionFailed, ErrCodeRateLimited:
		return true
	case ErrCodeRPCError:
		// Some RPC errors are temporary (5xx), others aren't (4xx)
		if statusCode, ok := e.Details["status_code"].(int); ok {
			return statusCode >= 500 || statusCode == 429
		}
		return false
	default:
		return false
	}
}

// IsRetryable indicates if this error should be retried
func (e *IndexerError) IsRetryable() bool {
	return e.IsTemporary()
}

// Constructor functions for each error type

// NewConfigError creates a configuration-related error
func NewConfigError(code ErrorCode, message string, details map[string]interface{}) *IndexerError {
	return &IndexerError{
		Code:      code,
		Message:   message,
		Details:   details,
		Timestamp: time.Now(),
	}
}

// NewNetworkError creates a network-related error
func NewNetworkError(code ErrorCode, message string, url string, statusCode int, cause error) *IndexerError {
	details := map[string]interface{}{
		"url": url,
	}
	if statusCode > 0 {
		details["status_code"] = statusCode
	}

	return &IndexerError{
		Code:      code,
		Message:   message,
		Details:   details,
		Timestamp: time.Now(),
		Cause:     cause,
	}
}

// NewBlockchainError creates a blockchain-related error
func NewBlockchainError(code ErrorCode, message string, chainName string, blockNumber string, cause error) *IndexerError {
	details := map[string]interface{}{
		"chain": chainName,
	}
	if blockNumber != "" {
		details["block_number"] = blockNumber
	}

	return &IndexerError{
		Code:      code,
		Message:   message,
		Details:   details,
		Timestamp: time.Now(),
		Cause:     cause,
	}
}

// NewValidationError creates a validation-related error
func NewValidationError(field string, value interface{}, message string) *IndexerError {
	return &IndexerError{
		Code:    ErrCodeValidationError,
		Message: fmt.Sprintf("validation failed for field '%s': %s", field, message),
		Details: map[string]interface{}{
			"field": field,
			"value": value,
		},
		Timestamp: time.Now(),
	}
}

// NewInternalError creates an internal system error
func NewInternalError(message string, cause error) *IndexerError {
	return &IndexerError{
		Code:      ErrCodeInternalError,
		Message:   message,
		Timestamp: time.Now(),
		Cause:     cause,
	}
}

// Wrap wraps an existing error with additional context
func Wrap(err error, code ErrorCode, message string) *IndexerError {
	if err == nil {
		return nil
	}

	// If it's already an IndexerError, add context
	if indexerErr, ok := err.(*IndexerError); ok {
		return &IndexerError{
			Code:      code,
			Message:   message,
			Details:   indexerErr.Details, // Preserve original details
			Timestamp: time.Now(),
			Cause:     indexerErr,
		}
	}

	// Wrap foreign error
	return &IndexerError{
		Code:      code,
		Message:   message,
		Timestamp: time.Now(),
		Cause:     err,
	}
}

// ErrorGroup aggregates multiple errors (useful for batch operations)
type ErrorGroup struct {
	errors []error
}

func NewErrorGroup() *ErrorGroup {
	return &ErrorGroup{}
}

func (eg *ErrorGroup) Add(err error) {
	if err != nil {
		eg.errors = append(eg.errors, err)
	}
}

func (eg *ErrorGroup) HasErrors() bool {
	return len(eg.errors) > 0
}

func (eg *ErrorGroup) Error() string {
	if len(eg.errors) == 0 {
		return "no errors"
	}

	if len(eg.errors) == 1 {
		return eg.errors[0].Error()
	}

	return fmt.Sprintf("multiple errors occurred (%d total): %v", len(eg.errors), eg.errors[0])
}

func (eg *ErrorGroup) Errors() []error {
	return eg.errors
}

// GetFirstRetryable returns the first retryable error in the group
func (eg *ErrorGroup) GetFirstRetryable() error {
	for _, err := range eg.errors {
		if indexerErr, ok := err.(*IndexerError); ok && indexerErr.IsRetryable() {
			return indexerErr
		}
	}
	return nil
}

/*
🎯 ERROR HANDLING DESIGN PRINCIPLES:

1. **STRUCTURED ERRORS**:
   • Error codes for programmatic handling
   • Rich context in Details map
   • Timestamps for debugging

2. **RETRY LOGIC**:
   • IsTemporary() method indicates retry-ability
   • Network errors are temporary, validation errors aren't
   • Status code based logic for HTTP errors

3. **ERROR WRAPPING**:
   • Preserve original error context
   • Add layer-specific information
   • Maintain error chain for debugging

4. **DOMAIN SPECIFIC**:
   • Blockchain-specific error types
   • Indexer operation context
   • Configuration and validation errors

5. **OPERATIONAL READY**:
   • JSON serializable for monitoring
   • Error aggregation for batch operations
   • Clear error categories for alerting

This error system will evolve with each phase:
- Phase 3: Concurrent error handling
- Phase 4: Database error integration
- Phase 5: Real-time error monitoring
- Phase 6: Multi-chain error coordination
- Phase 7: API error responses
*/