package finance_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/mikills/sel"
	"github.com/mikills/sel/finance"
)

func TestCreditLoanAndRiskFunctions(t *testing.T) {
	tests := []struct {
		name       string
		expression string
		wantType   string
	}{
		{"percent", `percent("8.25")`, sel.ValueTypeDecimal},
		{"bps", `bps(125)`, sel.ValueTypeDecimal},
		{"pmt", `round(pmt(percent("12") / 12, 12, 1200), 2)`, sel.ValueTypeDecimal},
		{"remaining balance", `remainingBalance(percent("12") / 12, 12, 1200, 6)`, sel.ValueTypeDecimal},
		{"expected loss money", `expectedLoss(percent("2"), percent("40"), money("10000", "USD"))`, sel.ValueTypeMoney},
		{"dti", `dti(4300, 10000)`, sel.ValueTypeDecimal},
		{"ltv", `ltv(80000, 100000)`, sel.ValueTypeDecimal},
		{"risk grade", `riskGrade(735)`, sel.ValueTypeString},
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

func TestProbabilityAndBayesianFunctions(t *testing.T) {
	tests := []string{
		`sigmoid(0)`,
		`logit(percent("50"))`,
		`odds(percent("20"))`,
		`probabilityFromOdds(0.25)`,
		`bayesUpdate(percent("5"), 2)`,
		`betaMean(12, 188)`,
		`betaPosteriorAlpha(12, 3)`,
		`betaPosteriorBeta(188, 97)`,
		`betaBinomialPredictive(12, 188, 1000)`,
		`normalCDF(0)`,
		`zScore(720, 680, 40)`,
		`pow(2, 10)`,
	}

	for _, expression := range tests {
		t.Run(expression, func(t *testing.T) {
			program, err := finance.NewEngine().Compile(expression)
			require.NoError(t, err)
			result, err := program.Evaluate(nil)
			require.NoError(t, err)
			require.Equal(t, sel.ValueTypeDecimal, result.Type)
		})
	}
}

func TestDatePolicyFuncs(t *testing.T) {
	tests := []struct {
		expression string
		wantType   string
	}{
		{`monthsBetween(date("2024-01-15"), date("2024-04-14"))`, sel.ValueTypeInteger},
		{`addMonths(date("2024-01-31"), 1)`, sel.ValueTypeDate},
		{`dayCount(date("2024-01-01"), date("2024-07-01"), "ACT/365")`, sel.ValueTypeDecimal},
		{`decision("REVIEW", [reason(TRUE, "HIGH_DTI", "Debt too high")], {"dti": percent("45")})`, sel.ValueTypeMap},
		{`reason(TRUE, "HIGH_DTI", "Debt too high")`, sel.ValueTypeMap},
		{`failIf(FALSE, "OK")`, sel.ValueTypeMap},
		{`grade(735, 760, "A", 720, "B", 680, "C", "D")`, sel.ValueTypeString},
	}

	for _, tt := range tests {
		t.Run(tt.expression, func(t *testing.T) {
			program, err := finance.NewEngine().Compile(tt.expression)
			require.NoError(t, err)
			result, err := program.Evaluate(nil)
			require.NoError(t, err)
			require.Equal(t, tt.wantType, result.Type)
		})
	}
}
