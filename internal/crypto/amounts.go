// Package crypto provides utilities for handling cryptocurrency amounts
// This package is designed for payment gateway operations requiring precision
package crypto

import (
	"errors"
	"fmt"
	"math/big"
	"strings"
)

var (
	// ErrInvalidAmount is returned when an amount string is malformed
	ErrInvalidAmount = errors.New("invalid amount format")

	// ErrNegativeAmount is returned when a negative amount is provided
	ErrNegativeAmount = errors.New("amount cannot be negative")

	// ErrExceedsDecimals is returned when amount has too many decimal places
	ErrExceedsDecimals = errors.New("amount exceeds maximum decimal places")

	// ErrZeroAmount is returned when amount is zero in contexts where it's not allowed
	ErrZeroAmount = errors.New("amount cannot be zero")
)

// Amount represents a cryptocurrency amount with precision handling
type Amount struct {
	raw      *big.Int // Raw amount (smallest unit)
	decimals int      // Number of decimal places for this token
}

// NewAmount creates a new Amount from a human-readable string
// Example: NewAmount("100.50", 6) for 100.50 USDT
func NewAmount(human string, decimals int) (*Amount, error) {
	if decimals < 0 || decimals > 78 {
		return nil, fmt.Errorf("invalid decimals: %d (must be 0-78)", decimals)
	}

	raw, err := convertToRaw(human, decimals)
	if err != nil {
		return nil, err
	}

	// Check for negative amounts
	if raw.Cmp(big.NewInt(0)) < 0 {
		return nil, ErrNegativeAmount
	}

	return &Amount{
		raw:      raw,
		decimals: decimals,
	}, nil
}

// NewAmountFromRaw creates a new Amount from raw big.Int value
func NewAmountFromRaw(raw *big.Int, decimals int) (*Amount, error) {
	if decimals < 0 || decimals > 78 {
		return nil, fmt.Errorf("invalid decimals: %d (must be 0-78)", decimals)
	}

	if raw.Cmp(big.NewInt(0)) < 0 {
		return nil, ErrNegativeAmount
	}

	return &Amount{
		raw:      big.NewInt(0).Set(raw), // Copy to avoid mutation
		decimals: decimals,
	}, nil
}

// Raw returns the raw amount as *big.Int (smallest unit)
func (a *Amount) Raw() *big.Int {
	return big.NewInt(0).Set(a.raw) // Return copy to prevent mutation
}

// Decimals returns the number of decimal places
func (a *Amount) Decimals() int {
	return a.decimals
}

// String returns human-readable amount
func (a *Amount) String() string {
	return convertToFormatted(a.raw, a.decimals)
}

// IsZero returns true if amount is zero
func (a *Amount) IsZero() bool {
	return a.raw.Cmp(big.NewInt(0)) == 0
}

// Compare compares this amount with another amount
// Returns: -1 if a < other, 0 if a == other, 1 if a > other
func (a *Amount) Compare(other *Amount) (int, error) {
	if a.decimals != other.decimals {
		return 0, fmt.Errorf("cannot compare amounts with different decimals: %d vs %d",
			a.decimals, other.decimals)
	}
	return a.raw.Cmp(other.raw), nil
}

// Add adds another amount to this amount
func (a *Amount) Add(other *Amount) (*Amount, error) {
	if a.decimals != other.decimals {
		return nil, fmt.Errorf("cannot add amounts with different decimals: %d vs %d",
			a.decimals, other.decimals)
	}

	result := big.NewInt(0).Add(a.raw, other.raw)
	return &Amount{
		raw:      result,
		decimals: a.decimals,
	}, nil
}

// Sub subtracts another amount from this amount
func (a *Amount) Sub(other *Amount) (*Amount, error) {
	if a.decimals != other.decimals {
		return nil, fmt.Errorf("cannot subtract amounts with different decimals: %d vs %d",
			a.decimals, other.decimals)
	}

	result := big.NewInt(0).Sub(a.raw, other.raw)
	if result.Cmp(big.NewInt(0)) < 0 {
		return nil, fmt.Errorf("subtraction would result in negative amount")
	}

	return &Amount{
		raw:      result,
		decimals: a.decimals,
	}, nil
}

// PaymentVerification represents the result of payment verification
type PaymentVerification struct {
	Expected     *Amount
	Received     *Amount
	Difference   *Amount
	Status       PaymentStatus
	IsAcceptable bool
}

// PaymentStatus represents the status of a payment verification
type PaymentStatus string

const (
	PaymentExact     PaymentStatus = "exact_match"
	PaymentOverpaid  PaymentStatus = "overpaid"
	PaymentUnderpaid PaymentStatus = "underpaid"
)

// VerifyPayment checks if received amount is acceptable for expected amount
// Overpayments are generally acceptable, underpayments are not
func VerifyPayment(expected, received *Amount) (*PaymentVerification, error) {
	if expected.decimals != received.decimals {
		return nil, fmt.Errorf("expected and received amounts have different decimals: %d vs %d",
			expected.decimals, received.decimals)
	}

	// Calculate difference (received - expected)
	diff := big.NewInt(0).Sub(received.raw, expected.raw)
	difference, _ := NewAmountFromRaw(big.NewInt(0).Abs(diff), expected.decimals)

	var status PaymentStatus
	var isAcceptable bool

	cmp := received.raw.Cmp(expected.raw)
	switch {
	case cmp == 0:
		status = PaymentExact
		isAcceptable = true
	case cmp > 0:
		status = PaymentOverpaid
		isAcceptable = true // Overpayments are acceptable
	default:
		status = PaymentUnderpaid
		isAcceptable = false // Underpayments are not acceptable
	}

	return &PaymentVerification{
		Expected:     expected,
		Received:     received,
		Difference:   difference,
		Status:       status,
		IsAcceptable: isAcceptable,
	}, nil
}

// AggregateAmounts sums multiple amounts (must have same decimals)
func AggregateAmounts(amounts ...*Amount) (*Amount, error) {
	if len(amounts) == 0 {
		return nil, fmt.Errorf("cannot aggregate empty amount list")
	}

	// Check all amounts have same decimals
	decimals := amounts[0].decimals
	for i, amount := range amounts {
		if amount.decimals != decimals {
			return nil, fmt.Errorf("amount at index %d has different decimals: %d vs %d",
				i, amount.decimals, decimals)
		}
	}

	// Sum all raw amounts
	total := big.NewInt(0)
	for _, amount := range amounts {
		total.Add(total, amount.raw)
	}

	return &Amount{
		raw:      total,
		decimals: decimals,
	}, nil
}

// Helper function: Convert human-readable amount to raw big.Int
func convertToRaw(human string, decimals int) (*big.Int, error) {
	if strings.TrimSpace(human) == "" {
		return nil, ErrInvalidAmount
	}

	// Create multiplier (10^decimals)
	multiplier := big.NewInt(10)
	multiplier.Exp(multiplier, big.NewInt(int64(decimals)), nil)

	// Handle decimal point
	parts := strings.Split(human, ".")
	if len(parts) > 2 {
		return nil, ErrInvalidAmount
	}

	wholePart := parts[0]
	decimalPart := ""

	// Validate whole part is numeric
	if wholePart == "" || wholePart == "-" {
		return nil, ErrInvalidAmount
	}

	if len(parts) > 1 {
		decimalPart = parts[1]
		// Check if decimal part exceeds allowed precision
		if len(decimalPart) > decimals {
			return nil, ErrExceedsDecimals
		}
		// Pad or trim decimal part to exact decimal places
		if len(decimalPart) < decimals {
			decimalPart += strings.Repeat("0", decimals-len(decimalPart))
		}
	} else {
		decimalPart = strings.Repeat("0", decimals)
	}

	// Combine whole and decimal parts
	combined := wholePart + decimalPart

	// Convert to big.Int
	result := big.NewInt(0)
	_, success := result.SetString(combined, 10)
	if !success {
		return nil, ErrInvalidAmount
	}

	return result, nil
}

// Helper function: Convert raw big.Int to human-readable string
func convertToFormatted(raw *big.Int, decimals int) string {
	if raw.Cmp(big.NewInt(0)) == 0 {
		return "0"
	}

	// Create divisor (10^decimals)
	divisor := big.NewInt(10)
	divisor.Exp(divisor, big.NewInt(int64(decimals)), nil)

	// Get whole and remainder parts
	wholePart := big.NewInt(0)
	remainder := big.NewInt(0)
	wholePart.DivMod(raw, divisor, remainder)

	// Handle zero decimals case
	if decimals == 0 {
		return wholePart.String()
	}

	// Format remainder with leading zeros
	remainderStr := remainder.String()
	for len(remainderStr) < decimals {
		remainderStr = "0" + remainderStr
	}

	// Remove trailing zeros from decimal part
	remainderStr = strings.TrimRight(remainderStr, "0")

	if remainderStr == "" {
		return wholePart.String()
	}

	return wholePart.String() + "." + remainderStr
}

// Common token configurations for convenience
var (
	// TokenUSDT represents USDT configuration (6 decimals)
	TokenUSDT = TokenConfig{Symbol: "USDT", Decimals: 6}

	// TokenUSDC represents USDC configuration (6 decimals)
	TokenUSDC = TokenConfig{Symbol: "USDC", Decimals: 6}

	// TokenDAI represents DAI configuration (18 decimals)
	TokenDAI = TokenConfig{Symbol: "DAI", Decimals: 18}

	// TokenETH represents ETH configuration (18 decimals)
	TokenETH = TokenConfig{Symbol: "ETH", Decimals: 18}
)

// TokenConfig represents a token's configuration
type TokenConfig struct {
	Symbol   string
	Decimals int
}

// NewAmountForToken creates a new amount for a specific token
func NewAmountForToken(human string, token TokenConfig) (*Amount, error) {
	return NewAmount(human, token.Decimals)
}