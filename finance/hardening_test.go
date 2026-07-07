package finance_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/mikills/sel"
	"github.com/mikills/sel/finance"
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
			program, err := finance.NewEngine().Compile(tt.expression)
			require.NoError(t, err)
			result, err := program.Evaluate(nil)
			require.NoError(t, err)
			require.Equal(t, sel.ValueTypeDecimal, result.Type)
			require.Equal(t, tt.want, result.Value.(sel.Decimal).String())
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
			program, err := finance.NewEngine().Compile(expression)
			require.NoError(t, err)
			_, err = program.Evaluate(nil)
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
		{"act365", `dayCount(date("2024-01-01"), date("2025-01-01"), "ACT/365")`, sel.ValueTypeDecimal},
		{"act360", `dayCount(date("2024-01-01"), date("2024-07-01"), "ACT/360")`, sel.ValueTypeDecimal},
		{"thirty360", `dayCount(date("2024-01-31"), date("2024-02-29"), "30/360")`, sel.ValueTypeDecimal},
		{"end of month", `addMonths(date("2024-01-31"), 1)`, sel.ValueTypeDate},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			program, err := finance.NewEngine().Compile(tt.expression)
			require.NoError(t, err)
			result, err := program.Evaluate(nil)
			require.NoError(t, err)
			require.Equal(t, tt.wantType, result.Type)
		})
	}
}
