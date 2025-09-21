package crypto

import (
	"math/big"
	"testing"
)

func TestNewAmount(t *testing.T) {
	tests := []struct {
		name     string
		human    string
		decimals int
		wantRaw  string
		wantErr  bool
	}{
		{"valid USDT", "100.50", 6, "100500000", false},
		{"valid ETH", "1.5", 18, "1500000000000000000", false},
		{"zero amount", "0", 6, "0", false},
		{"no decimals", "100", 6, "100000000", false},
		{"max precision USDT", "100.123456", 6, "100123456", false},
		{"invalid format", "invalid", 6, "", true},
		{"negative amount", "-100", 6, "", true},
		{"too many decimals", "100.1234567", 6, "", true},
		{"empty string", "", 6, "", true},
		{"just minus", "-", 6, "", true},
		{"invalid decimals", "100", -1, "", true},
		{"excessive decimals", "100", 79, "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			amount, err := NewAmount(tt.human, tt.decimals)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewAmount() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr {
				if amount.Raw().String() != tt.wantRaw {
					t.Errorf("NewAmount() raw = %v, want %v", amount.Raw().String(), tt.wantRaw)
				}
				if amount.Decimals() != tt.decimals {
					t.Errorf("NewAmount() decimals = %v, want %v", amount.Decimals(), tt.decimals)
				}
			}
		})
	}
}

func TestNewAmountFromRaw(t *testing.T) {
	tests := []struct {
		name     string
		raw      string
		decimals int
		wantErr  bool
	}{
		{"valid positive", "100500000", 6, false},
		{"zero", "0", 6, false},
		{"negative", "-100", 6, true},
		{"invalid decimals", "100", -1, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			raw := big.NewInt(0)
			raw.SetString(tt.raw, 10)

			amount, err := NewAmountFromRaw(raw, tt.decimals)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewAmountFromRaw() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr {
				if amount.Raw().String() != tt.raw {
					t.Errorf("NewAmountFromRaw() raw = %v, want %v", amount.Raw().String(), tt.raw)
				}
			}
		})
	}
}

func TestAmount_String(t *testing.T) {
	tests := []struct {
		name     string
		human    string
		decimals int
		want     string
	}{
		{"USDT with decimals", "100.50", 6, "100.5"},
		{"USDT full precision", "100.123456", 6, "100.123456"},
		{"whole number", "100", 6, "100"},
		{"zero", "0", 6, "0"},
		{"ETH amount", "1.5", 18, "1.5"},
		{"remove trailing zeros", "100.100000", 6, "100.1"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			amount, err := NewAmount(tt.human, tt.decimals)
			if err != nil {
				t.Fatalf("NewAmount() error = %v", err)
			}
			if got := amount.String(); got != tt.want {
				t.Errorf("Amount.String() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestAmount_Compare(t *testing.T) {
	amount1, _ := NewAmount("100.50", 6)
	amount2, _ := NewAmount("100.49", 6)
	amount3, _ := NewAmount("100.50", 6)
	amountDifferentDecimals, _ := NewAmount("100.50", 18)

	tests := []struct {
		name    string
		a       *Amount
		b       *Amount
		want    int
		wantErr bool
	}{
		{"greater than", amount1, amount2, 1, false},
		{"less than", amount2, amount1, -1, false},
		{"equal", amount1, amount3, 0, false},
		{"different decimals", amount1, amountDifferentDecimals, 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.a.Compare(tt.b)
			if (err != nil) != tt.wantErr {
				t.Errorf("Amount.Compare() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("Amount.Compare() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestAmount_Add(t *testing.T) {
	amount1, _ := NewAmount("100.50", 6)
	amount2, _ := NewAmount("25.123456", 6)
	amountDifferentDecimals, _ := NewAmount("100.50", 18)

	tests := []struct {
		name    string
		a       *Amount
		b       *Amount
		want    string
		wantErr bool
	}{
		{"valid addition", amount1, amount2, "125.623456", false},
		{"different decimals", amount1, amountDifferentDecimals, "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.a.Add(tt.b)
			if (err != nil) != tt.wantErr {
				t.Errorf("Amount.Add() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && got.String() != tt.want {
				t.Errorf("Amount.Add() = %v, want %v", got.String(), tt.want)
			}
		})
	}
}

func TestAmount_Sub(t *testing.T) {
	amount1, _ := NewAmount("100.50", 6)
	amount2, _ := NewAmount("25.123456", 6)
	amount3, _ := NewAmount("200", 6)

	tests := []struct {
		name    string
		a       *Amount
		b       *Amount
		want    string
		wantErr bool
	}{
		{"valid subtraction", amount1, amount2, "75.376544", false},
		{"would be negative", amount1, amount3, "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.a.Sub(tt.b)
			if (err != nil) != tt.wantErr {
				t.Errorf("Amount.Sub() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && got.String() != tt.want {
				t.Errorf("Amount.Sub() = %v, want %v", got.String(), tt.want)
			}
		})
	}
}

func TestVerifyPayment(t *testing.T) {
	expected, _ := NewAmount("100.50", 6)

	tests := []struct {
		name         string
		received     string
		wantStatus   PaymentStatus
		wantAccepted bool
	}{
		{"exact match", "100.50", PaymentExact, true},
		{"overpaid", "100.51", PaymentOverpaid, true},
		{"underpaid", "100.49", PaymentUnderpaid, false},
		{"tiny overpayment", "100.500001", PaymentOverpaid, true},
		{"tiny underpayment", "100.499999", PaymentUnderpaid, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			received, err := NewAmount(tt.received, 6)
			if err != nil {
				t.Fatalf("NewAmount() error = %v", err)
			}

			verification, err := VerifyPayment(expected, received)
			if err != nil {
				t.Fatalf("VerifyPayment() error = %v", err)
			}

			if verification.Status != tt.wantStatus {
				t.Errorf("VerifyPayment() status = %v, want %v", verification.Status, tt.wantStatus)
			}
			if verification.IsAcceptable != tt.wantAccepted {
				t.Errorf("VerifyPayment() acceptable = %v, want %v", verification.IsAcceptable, tt.wantAccepted)
			}
		})
	}
}

func TestAggregateAmounts(t *testing.T) {
	amount1, _ := NewAmount("50.25", 6)
	amount2, _ := NewAmount("30.75", 6)
	amount3, _ := NewAmount("19.50", 6)
	amountDifferentDecimals, _ := NewAmount("10", 18)

	tests := []struct {
		name    string
		amounts []*Amount
		want    string
		wantErr bool
	}{
		{"valid aggregation", []*Amount{amount1, amount2, amount3}, "100.5", false},
		{"single amount", []*Amount{amount1}, "50.25", false},
		{"empty list", []*Amount{}, "", true},
		{"different decimals", []*Amount{amount1, amountDifferentDecimals}, "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := AggregateAmounts(tt.amounts...)
			if (err != nil) != tt.wantErr {
				t.Errorf("AggregateAmounts() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && got.String() != tt.want {
				t.Errorf("AggregateAmounts() = %v, want %v", got.String(), tt.want)
			}
		})
	}
}

func TestTokenConfigurations(t *testing.T) {
	tests := []struct {
		name     string
		token    TokenConfig
		amount   string
		wantRaw  string
	}{
		{"USDT", TokenUSDT, "100.123456", "100123456"},
		{"USDC", TokenUSDC, "100.123456", "100123456"},
		{"DAI", TokenDAI, "100.123456789012345678", "100123456789012345678"},
		{"ETH", TokenETH, "1.5", "1500000000000000000"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			amount, err := NewAmountForToken(tt.amount, tt.token)
			if err != nil {
				t.Fatalf("NewAmountForToken() error = %v", err)
			}
			if amount.Raw().String() != tt.wantRaw {
				t.Errorf("NewAmountForToken() raw = %v, want %v", amount.Raw().String(), tt.wantRaw)
			}
		})
	}
}

func TestAmount_IsZero(t *testing.T) {
	zeroAmount, _ := NewAmount("0", 6)
	nonZeroAmount, _ := NewAmount("0.000001", 6)

	if !zeroAmount.IsZero() {
		t.Error("Expected zero amount to return true for IsZero()")
	}
	if nonZeroAmount.IsZero() {
		t.Error("Expected non-zero amount to return false for IsZero()")
	}
}

func TestAmount_Raw_ImmutableCopy(t *testing.T) {
	amount, _ := NewAmount("100.50", 6)
	raw1 := amount.Raw()
	raw2 := amount.Raw()

	// Modify one copy
	raw1.Add(raw1, big.NewInt(1000000)) // Add 1 USDT

	// Should not affect the other copy or original
	if raw1.Cmp(raw2) == 0 {
		t.Error("Raw() should return independent copies")
	}
	if amount.String() != "100.5" {
		t.Error("Original amount should not be affected by raw modifications")
	}
}