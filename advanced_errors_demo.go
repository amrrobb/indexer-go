package main

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// 🔍 ADVANCED ERROR HANDLING PATTERNS
// This will make you think like a senior Go developer

func main() {
	fmt.Println("🚨 Advanced Go Error Handling Patterns")
	fmt.Println("======================================")

	fmt.Println("\n1️⃣ Basic vs Advanced Error Handling:")
	demonstrateBasicVsAdvanced()

	fmt.Println("\n2️⃣ Custom Error Types:")
	demonstrateCustomErrors()

	fmt.Println("\n3️⃣ Error Wrapping and Context:")
	demonstrateErrorWrapping()

	fmt.Println("\n4️⃣ Error Handling Strategies:")
	demonstrateErrorStrategies()

	fmt.Println("\n5️⃣ Real-world Error Patterns:")
	demonstrateRealWorldPatterns()
}

// 1️⃣ Basic vs Advanced Error Handling

// ❌ BASIC (beginner level) - what you might write initially
func fetchDataBasic(url string) (string, error) {
	if url == "" {
		return "", errors.New("URL is empty")
	}

	if strings.Contains(url, "bad") {
		return "", errors.New("request failed")
	}

	return "data from " + url, nil
}

// ✅ ADVANCED (production level) - what you should write
func fetchDataAdvanced(url string) (string, error) {
	if url == "" {
		return "", &ValidationError{
			Field:   "url",
			Value:   url,
			Message: "URL cannot be empty",
		}
	}

	if strings.Contains(url, "bad") {
		return "", &NetworkError{
			URL:        url,
			StatusCode: 400,
			Message:    "Bad Request: invalid URL format",
			Timestamp:  time.Now(),
		}
	}

	return "data from " + url, nil
}

func demonstrateBasicVsAdvanced() {
	fmt.Println("❌ Basic error handling:")
	_, err := fetchDataBasic("")
	if err != nil {
		fmt.Printf("  Error: %v\n", err)
		fmt.Println("  Problem: Generic error, no context, hard to debug")
	}

	fmt.Println("\n✅ Advanced error handling:")
	_, err = fetchDataAdvanced("")
	if err != nil {
		fmt.Printf("  Error: %v\n", err)
		fmt.Println("  Benefits: Structured, contextual, actionable")

		// Can handle different error types differently
		switch e := err.(type) {
		case *ValidationError:
			fmt.Printf("  Validation issue with field: %s\n", e.Field)
		case *NetworkError:
			fmt.Printf("  Network issue at: %s\n", e.Timestamp.Format(time.RFC3339))
		}
	}
}

// 2️⃣ Custom Error Types

// ValidationError for input validation issues
type ValidationError struct {
	Field   string `json:"field"`
	Value   string `json:"value"`
	Message string `json:"message"`
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation error in field '%s': %s", e.Field, e.Message)
}

// NetworkError for HTTP/network issues
type NetworkError struct {
	URL        string    `json:"url"`
	StatusCode int       `json:"status_code"`
	Message    string    `json:"message"`
	Timestamp  time.Time `json:"timestamp"`
}

func (e *NetworkError) Error() string {
	return fmt.Sprintf("network error (%d) for %s: %s", e.StatusCode, e.URL, e.Message)
}

// Temporary interface - some errors are temporary and can be retried
func (e *NetworkError) Temporary() bool {
	return e.StatusCode >= 500 || e.StatusCode == 429 // Server errors or rate limiting
}

// BusinessLogicError for domain-specific issues
type BusinessLogicError struct {
	Operation string `json:"operation"`
	Reason    string `json:"reason"`
	Details   map[string]interface{} `json:"details,omitempty"`
}

func (e *BusinessLogicError) Error() string {
	return fmt.Sprintf("business logic error in %s: %s", e.Operation, e.Reason)
}

func demonstrateCustomErrors() {
	fmt.Println("🏗️ Custom Error Types for Different Scenarios:")

	// Validation error
	validateUser := func(email string) error {
		if !strings.Contains(email, "@") {
			return &ValidationError{
				Field:   "email",
				Value:   email,
				Message: "must contain @ symbol",
			}
		}
		return nil
	}

	err := validateUser("invalid-email")
	if err != nil {
		fmt.Printf("  Validation: %v\n", err)
	}

	// Network error
	makeRequest := func(url string) error {
		return &NetworkError{
			URL:        url,
			StatusCode: 503,
			Message:    "Service Temporarily Unavailable",
			Timestamp:  time.Now(),
		}
	}

	err = makeRequest("https://api.example.com")
	if err != nil {
		fmt.Printf("  Network: %v\n", err)

		// Check if error is temporary
		if netErr, ok := err.(*NetworkError); ok && netErr.Temporary() {
			fmt.Println("  → This error is temporary, retry recommended")
		}
	}

	// Business logic error
	processPayment := func(amount float64) error {
		return &BusinessLogicError{
			Operation: "payment_processing",
			Reason:    "insufficient_funds",
			Details: map[string]interface{}{
				"requested_amount": amount,
				"available_balance": 50.0,
			},
		}
	}

	err = processPayment(100.0)
	if err != nil {
		fmt.Printf("  Business: %v\n", err)
	}
}

// 3️⃣ Error Wrapping and Context

// ChainError wraps multiple errors to show the call chain
type ChainError struct {
	Message string
	Cause   error
}

func (e *ChainError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Cause)
	}
	return e.Message
}

func (e *ChainError) Unwrap() error {
	return e.Cause
}

// Service layer functions that wrap errors with context
func databaseOperation() error {
	return errors.New("connection timeout")
}

func repositoryGetUser(id int) error {
	err := databaseOperation()
	if err != nil {
		return &ChainError{
			Message: fmt.Sprintf("failed to get user %d from database", id),
			Cause:   err,
		}
	}
	return nil
}

func serviceGetUser(id int) error {
	err := repositoryGetUser(id)
	if err != nil {
		return &ChainError{
			Message: "user service operation failed",
			Cause:   err,
		}
	}
	return nil
}

func handlerGetUser(userID string) error {
	id, err := strconv.Atoi(userID)
	if err != nil {
		return &ValidationError{
			Field:   "user_id",
			Value:   userID,
			Message: "must be a valid integer",
		}
	}

	err = serviceGetUser(id)
	if err != nil {
		return &ChainError{
			Message: "HTTP handler failed to process request",
			Cause:   err,
		}
	}
	return nil
}

func demonstrateErrorWrapping() {
	fmt.Println("🔗 Error Wrapping for Context and Debugging:")

	err := handlerGetUser("abc")
	if err != nil {
		fmt.Printf("  Final error: %v\n", err)

		// Unwrap to see the chain
		fmt.Println("  Error chain:")
		current := err
		level := 1
		for current != nil {
			fmt.Printf("    %d. %s\n", level, current.Error())

			// Try to unwrap
			if unwrapper, ok := current.(interface{ Unwrap() error }); ok {
				current = unwrapper.Unwrap()
			} else {
				break
			}
			level++
		}

		// Check for specific error types in the chain
		var validationErr *ValidationError
		if errors.As(err, &validationErr) {
			fmt.Printf("  → Found validation error for field: %s\n", validationErr.Field)
		}
	}
}

// 4️⃣ Error Handling Strategies

// Retry strategy for temporary errors
func withRetry(operation func() error, maxRetries int) error {
	var lastErr error

	for attempt := 1; attempt <= maxRetries; attempt++ {
		err := operation()
		if err == nil {
			return nil // Success!
		}

		lastErr = err

		// Check if error is temporary (custom interface)
		if temp, ok := err.(interface{ Temporary() bool }); ok && temp.Temporary() {
			fmt.Printf("  Attempt %d failed (temporary error), retrying...\n", attempt)
			time.Sleep(time.Duration(attempt) * 100 * time.Millisecond) // Exponential backoff
			continue
		}

		// Non-temporary error, don't retry
		fmt.Printf("  Attempt %d failed (permanent error), stopping\n", attempt)
		break
	}

	return &ChainError{
		Message: fmt.Sprintf("operation failed after %d attempts", maxRetries),
		Cause:   lastErr,
	}
}

// Circuit breaker pattern (simplified)
type CircuitBreaker struct {
	failureCount    int
	failureLimit    int
	lastFailureTime time.Time
	timeout         time.Duration
}

func (cb *CircuitBreaker) Call(operation func() error) error {
	// Check if circuit is open (too many recent failures)
	if cb.failureCount >= cb.failureLimit {
		if time.Since(cb.lastFailureTime) < cb.timeout {
			return &BusinessLogicError{
				Operation: "circuit_breaker",
				Reason:    "circuit_open",
				Details:   map[string]interface{}{"failures": cb.failureCount},
			}
		}
		// Timeout passed, try again
		cb.failureCount = 0
	}

	err := operation()
	if err != nil {
		cb.failureCount++
		cb.lastFailureTime = time.Now()
		return err
	}

	// Success, reset failure count
	cb.failureCount = 0
	return nil
}

func demonstrateErrorStrategies() {
	fmt.Println("🛡️ Error Handling Strategies:")

	// Retry strategy
	fmt.Println("\n  Retry Strategy:")
	unreliableOperation := func() error {
		// Simulate a temporarily failing operation
		return &NetworkError{StatusCode: 503, Message: "Service Unavailable", Timestamp: time.Now()}
	}

	err := withRetry(unreliableOperation, 3)
	if err != nil {
		fmt.Printf("    Final result: %v\n", err)
	}

	// Circuit breaker
	fmt.Println("\n  Circuit Breaker:")
	cb := &CircuitBreaker{failureLimit: 3, timeout: 5 * time.Second}

	failingOperation := func() error {
		return errors.New("always fails")
	}

	// Trigger failures
	for i := 1; i <= 5; i++ {
		err := cb.Call(failingOperation)
		fmt.Printf("    Call %d: %v\n", i, err)
	}
}

// 5️⃣ Real-world Error Patterns

// Result pattern - return result and error together
type Result[T any] struct {
	Value T
	Error error
}

func (r Result[T]) IsSuccess() bool {
	return r.Error == nil
}

func (r Result[T]) Unwrap() (T, error) {
	return r.Value, r.Error
}

// Blockchain operation that might fail
func getBlockNumber(chainName string) Result[string] {
	if chainName == "invalid" {
		return Result[string]{
			Error: &ValidationError{
				Field:   "chain_name",
				Value:   chainName,
				Message: "unsupported blockchain",
			},
		}
	}

	if chainName == "offline" {
		return Result[string]{
			Error: &NetworkError{
				StatusCode: 503,
				Message:    "blockchain node is offline",
				Timestamp:  time.Now(),
			},
		}
	}

	return Result[string]{
		Value: "0x164e198",
		Error: nil,
	}
}

// Error aggregation for multiple operations
type ErrorGroup struct {
	errors []error
}

func (eg *ErrorGroup) Add(err error) {
	if err != nil {
		eg.errors = append(eg.errors, err)
	}
}

func (eg *ErrorGroup) Error() string {
	if len(eg.errors) == 0 {
		return "no errors"
	}

	var messages []string
	for i, err := range eg.errors {
		messages = append(messages, fmt.Sprintf("%d: %v", i+1, err))
	}

	return fmt.Sprintf("multiple errors occurred: %s", strings.Join(messages, "; "))
}

func (eg *ErrorGroup) HasErrors() bool {
	return len(eg.errors) > 0
}

func demonstrateRealWorldPatterns() {
	fmt.Println("🌍 Real-world Error Patterns:")

	// Result pattern
	fmt.Println("\n  Result Pattern:")
	chains := []string{"ethereum", "invalid", "offline", "polygon"}

	for _, chain := range chains {
		result := getBlockNumber(chain)
		if result.IsSuccess() {
			fmt.Printf("    %s: %s ✅\n", chain, result.Value)
		} else {
			fmt.Printf("    %s: %v ❌\n", chain, result.Error)
		}
	}

	// Error aggregation
	fmt.Println("\n  Error Aggregation:")
	var eg ErrorGroup

	// Simulate multiple operations
	validateUser := func(email string) error {
		if !strings.Contains(email, "@") {
			return &ValidationError{Field: "email", Value: email, Message: "must contain @ symbol"}
		}
		return nil
	}
	eg.Add(validateUser("invalid-email"))
	eg.Add(getBlockNumber("invalid").Error)
	eg.Add(nil) // This one succeeds

	if eg.HasErrors() {
		fmt.Printf("    Aggregated errors: %v\n", eg.Error())
	}
}

/*
🎯 KEY TAKEAWAYS FOR PRODUCTION CODE:

1. **CUSTOM ERROR TYPES**:
   ✅ Use structs that implement error interface
   ✅ Include context (field names, values, timestamps)
   ✅ Make errors actionable and debuggable

2. **ERROR WRAPPING**:
   ✅ Wrap errors with context as they bubble up
   ✅ Use errors.As() and errors.Is() for type checking
   ✅ Provide full error chain for debugging

3. **ERROR STRATEGIES**:
   ✅ Retry for temporary failures
   ✅ Circuit breaker for cascading failures
   ✅ Graceful degradation when possible

4. **TESTING CONSIDERATIONS**:
   ✅ Test error cases, not just happy path
   ✅ Use interfaces to inject mock errors
   ✅ Test error handling strategies

5. **PRODUCTION PATTERNS**:
   ✅ Log errors with context
   ✅ Monitor error rates and types
   ✅ Have escalation paths for critical errors

📚 NEXT LEVEL CONCEPTS:
- Error metrics and monitoring
- Structured logging with errors
- Error handling in concurrent code
- gRPC/HTTP error status mapping
*/