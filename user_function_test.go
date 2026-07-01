package sel

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestUserDefinedFunctions(t *testing.T) {
	tests := []struct {
		name       string
		expression string
		wantType   string
		wantValue  any
	}{
		{
			name:       "simple function",
			expression: `fn addOne(x) { x + 1 }; addOne(41)`,
			wantType:   ValueTypeInteger,
			wantValue:  int64(42),
		},
		{
			name:       "multi arg function",
			expression: `fn monthlyPayment(rate, periods, principal) { round(pmt(rate / 12, periods, principal), 2) }; monthlyPayment(percent("12"), 12, 1200)`,
			wantType:   ValueTypeDecimal,
		},
		{
			name:       "closure captures previous variables",
			expression: `var maxDTI = percent("43"); fn passesDTI(debt, income) { dti(debt, income) <= maxDTI }; passesDTI(4000, 10000)`,
			wantType:   ValueTypeBool,
			wantValue:  true,
		},
		{
			name: "structured payload",
			expression: `
				fn reasonForDTI(ratio, limit) { IF ratio > limit
					THEN {"code": "HIGH_DTI", "value": ratio}
					ELSE {"code": "DTI_OK", "value": ratio} };
				var ratio = dti(4500, 10000);
				decision(IF ratio > percent("43") THEN "REVIEW" ELSE "APPROVE", [reasonForDTI(ratio, percent("43"))], {"dti": ratio})
			`,
			wantType: ValueTypeMap,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Evaluate(nil, tt.expression, nil)
			require.NoError(t, err)
			require.Equal(t, tt.wantType, result.Type)
			if tt.wantValue != nil {
				require.Equal(t, tt.wantValue, result.Value)
			}
		})
	}
}

func TestUserDefinedFunctionErrors(t *testing.T) {
	tests := []string{
		`fn round(x) { x }; round(1)`,
		`fn add(x) { x + 1 }; add()`,
		`fn f(x, x) { x }`,
	}

	for _, expression := range tests {
		t.Run(expression, func(t *testing.T) {
			_, err := Evaluate(nil, expression, nil)
			require.Error(t, err)
		})
	}
}
