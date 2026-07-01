package sel

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCreditLoanAndRiskFunctions(t *testing.T) {
	tests := []struct {
		name       string
		expression string
		wantType   string
	}{
		{"percent", `percent("8.25")`, ValueTypeDecimal},
		{"bps", `bps(125)`, ValueTypeDecimal},
		{"pmt", `round(pmt(percent("12") / 12, 12, 1200), 2)`, ValueTypeDecimal},
		{"remaining balance", `remainingBalance(percent("12") / 12, 12, 1200, 6)`, ValueTypeDecimal},
		{"expected loss money", `expectedLoss(percent("2"), percent("40"), money("10000", "USD"))`, ValueTypeMoney},
		{"dti", `dti(4300, 10000)`, ValueTypeDecimal},
		{"ltv", `ltv(80000, 100000)`, ValueTypeDecimal},
		{"risk grade", `riskGrade(735)`, ValueTypeString},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Evaluate(nil, tt.expression, nil)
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
			result, err := Evaluate(nil, expression, nil)
			require.NoError(t, err)
			require.Equal(t, ValueTypeDecimal, result.Type)
		})
	}
}

func TestCollectionModelingFunctions(t *testing.T) {
	tests := []struct {
		expression string
		wantType   string
		wantValue  any
	}{
		{`count([1, 2, 3, 4], item > 2)`, ValueTypeInteger, int64(2)},
		{`any([1, 2, 3], item > 2)`, ValueTypeBool, true},
		{`all([1, 2, 3], item > 0)`, ValueTypeBool, true},
		{`reduce([1, 2, 3], 0, acc + item)`, ValueTypeInteger, int64(6)},
		{`len(map([1, 2, 3], item * 2))`, ValueTypeInteger, int64(3)},
		{`round(dot([1, 2, 3], [4, 5, 6]), 0)`, ValueTypeDecimal, nil},
	}

	for _, tt := range tests {
		t.Run(tt.expression, func(t *testing.T) {
			result, err := Evaluate(nil, tt.expression, nil)
			require.NoError(t, err)
			require.Equal(t, tt.wantType, result.Type)
			if tt.wantValue != nil {
				require.Equal(t, tt.wantValue, result.Value)
			}
		})
	}
}

func TestDatePolicyFuncs(t *testing.T) {
	tests := []struct {
		expression string
		wantType   string
	}{
		{`monthsBetween(date("2024-01-15"), date("2024-04-14"))`, ValueTypeInteger},
		{`addMonths(date("2024-01-31"), 1)`, ValueTypeDate},
		{`dayCount(date("2024-01-01"), date("2024-07-01"), "ACT/365")`, ValueTypeDecimal},
		{`decision("REVIEW", [reason(TRUE, "HIGH_DTI", "Debt too high")], {"dti": percent("45")})`, ValueTypeMap},
		{`reason(TRUE, "HIGH_DTI", "Debt too high")`, ValueTypeMap},
		{`failIf(FALSE, "OK")`, ValueTypeMap},
		{`grade(735, 760, "A", 720, "B", 680, "C", "D")`, ValueTypeString},
	}

	for _, tt := range tests {
		t.Run(tt.expression, func(t *testing.T) {
			result, err := Evaluate(nil, tt.expression, nil)
			require.NoError(t, err)
			require.Equal(t, tt.wantType, result.Type)
		})
	}
}
