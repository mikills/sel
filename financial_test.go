package sel

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDecimalFinancialMathIsExact(t *testing.T) {
	result, err := Evaluate(nil, `decimal("0.1") + decimal("0.2")`, nil)
	require.NoError(t, err)
	require.Equal(t, ValueTypeDecimal, result.Type)
	require.Equal(t, "0.3", result.Value.(Decimal).String())
}

func TestMoneyOperations(t *testing.T) {
	result, err := Evaluate(nil, `money("10.25", "usd") + money("5.75", "USD")`, nil)
	require.NoError(t, err)
	require.Equal(t, ValueTypeMoney, result.Type)

	money := result.Value.(Money)
	require.Equal(t, "USD", money.Currency)
	require.Equal(t, "16", money.Amount.String())
}

func TestMoneyRejectsCurrencyMismatch(t *testing.T) {
	_, err := Evaluate(nil, `money("10", "USD") + money("10", "EUR")`, nil)
	require.ErrorContains(t, err, "currency mismatch")
}

func TestRoundingFunctions(t *testing.T) {
	tests := []struct {
		expression string
		expected   string
	}{
		{`round(decimal("1.005"), 2)`, "1.01"},
		{`bankersRound(decimal("2.225"), 2)`, "2.22"},
		{`ceil(decimal("1.231"), 2)`, "1.24"},
		{`floor(decimal("1.239"), 2)`, "1.23"},
		{`roundDown(decimal("-1.239"), 2)`, "-1.23"},
		{`roundUp(decimal("-1.231"), 2)`, "-1.24"},
	}

	for _, tt := range tests {
		t.Run(tt.expression, func(t *testing.T) {
			result, err := Evaluate(nil, tt.expression, nil)
			require.NoError(t, err)
			require.Equal(t, tt.expected, result.Value.(Decimal).String())
		})
	}
}

func TestCompileProgramEvaluate(t *testing.T) {
	program, err := Compile(`round(money("10.005", "USD"), 2)`)
	require.NoError(t, err)

	result, err := program.Evaluate(nil)
	require.NoError(t, err)
	require.Equal(t, ValueTypeMoney, result.Type)
	require.Equal(t, "USD 10.01", result.Value.(Money).String())
}

func TestEvaluateWithTrace(t *testing.T) {
	program, err := Compile(`var subtotal = money("10", "USD"); round(subtotal * decimal("1.0825"), 2)`)
	require.NoError(t, err)

	result, trace, err := program.EvaluateWithTrace(map[string]Value{})
	require.NoError(t, err)
	require.Equal(t, ValueTypeMoney, result.Type)
	require.NotNil(t, trace.Result)
	require.NotEmpty(t, trace.Steps)
	require.Equal(t, result, trace.Result)
}
