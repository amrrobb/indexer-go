// Package crypto provides database integration for amount handling
package crypto

import (
	"math/big"

	"indexer-go/internal/database"
)

// AmountFromPayment creates an Amount from a database Payment record
func AmountFromPayment(payment *database.Payment, currency *database.Currency) (*Amount, error) {
	raw := big.NewInt(0)
	_, success := raw.SetString(payment.Amount, 10)
	if !success {
		return nil, ErrInvalidAmount
	}

	return NewAmountFromRaw(raw, currency.Decimals)
}

// AmountToPayment converts an Amount to database Payment amount field
func AmountToPayment(amount *Amount) string {
	return amount.Raw().String()
}

// GetTokenConfigFromCurrency creates a TokenConfig from database Currency
func GetTokenConfigFromCurrency(currency *database.Currency) TokenConfig {
	return TokenConfig{
		Symbol:   currency.Symbol,
		Decimals: currency.Decimals,
	}
}

// PaymentVerificationResult represents payment verification with database context
type PaymentVerificationResult struct {
	*PaymentVerification
	Payment  *database.Payment
	Currency *database.Currency
}

// VerifyPaymentFromDB verifies a payment from database records
func VerifyPaymentFromDB(expectedAmount *Amount, payment *database.Payment, currency *database.Currency) (*PaymentVerificationResult, error) {
	receivedAmount, err := AmountFromPayment(payment, currency)
	if err != nil {
		return nil, err
	}

	verification, err := VerifyPayment(expectedAmount, receivedAmount)
	if err != nil {
		return nil, err
	}

	return &PaymentVerificationResult{
		PaymentVerification: verification,
		Payment:             payment,
		Currency:            currency,
	}, nil
}

// AggregatePaymentsFromDB aggregates multiple payments from database
func AggregatePaymentsFromDB(payments []*database.Payment, currency *database.Currency) (*Amount, error) {
	amounts := make([]*Amount, len(payments))

	for i, payment := range payments {
		amount, err := AmountFromPayment(payment, currency)
		if err != nil {
			return nil, err
		}
		amounts[i] = amount
	}

	return AggregateAmounts(amounts...)
}

// CreatePaymentAmount creates a new payment amount for database storage
func CreatePaymentAmount(humanAmount string, currency *database.Currency) (string, error) {
	amount, err := NewAmount(humanAmount, currency.Decimals)
	if err != nil {
		return "", err
	}

	return AmountToPayment(amount), nil
}