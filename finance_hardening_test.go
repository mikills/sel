package sel

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLoanFunctionEdgeCases(t *testing.T) {
	tests := []struct {
		name       string
		expression string
		want       string
	}{
		{"zero rate payment", `round(pmt(0, 12, 1200), 2)`, "100"},
		{"zero rate balance", `round(remainingBalance(0, 12, 1200, 6), 2)`, "600"},
		{"interest first period", `round(interestPayment(percent("12") / 12, 12, 1200, 1), 2)`, "12"},
		{"principal first period", `round(principalPayment(percent("12") / 12, 12, 1200, 1), 2)`, "94.62"},
		{"effective annual rate", `round(effectiveAnnualRate(percent("12"), 12), 6)`, "0.126825"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Evaluate(nil, tt.expression, nil)
			require.NoError(t, err)
			require.Equal(t, ValueTypeDecimal, result.Type)
			require.Equal(t, tt.want, result.Value.(Decimal).String())
		})
	}
}

func TestFinanceInvalidInputs(t *testing.T) {
	tests := []string{
		`pmt(percent("12"), 0, 1000)`,
		`pmt(percent("12"), 12, -1000)`,
		`npv(percent("10"), ["bad"])`,
	}

	for _, expression := range tests {
		t.Run(expression, func(t *testing.T) {
			_, err := Evaluate(nil, expression, nil)
			require.Error(t, err)
		})
	}
}

func TestDateConventionEdgeCases(t *testing.T) {
	tests := []struct {
		name       string
		expression string
		wantType   string
	}{
		{"act365", `dayCount(date("2024-01-01"), date("2025-01-01"), "ACT/365")`, ValueTypeDecimal},
		{"act360", `dayCount(date("2024-01-01"), date("2024-07-01"), "ACT/360")`, ValueTypeDecimal},
		{"thirty360", `dayCount(date("2024-01-31"), date("2024-02-29"), "30/360")`, ValueTypeDecimal},
		{"end of month", `addMonths(date("2024-01-31"), 1)`, ValueTypeDate},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Evaluate(nil, tt.expression, nil)
			require.NoError(t, err)
			require.Equal(t, tt.wantType, result.Type)
		})
	}
}
