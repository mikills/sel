package sim

import (
	"testing"

	"github.com/mikills/sel"
	"github.com/stretchr/testify/require"
)

func runDecimalExactnessScenario(h *Harness) {
	context := h.CreditContext()
	h.AssertDeterministic(`decimal("0.1") + decimal("0.2")`, nil, context)
	h.AssertDeterministic(`round(decimal("1.005"), 2)`, nil, context)
	h.AssertDeterministic(`bankersRound(decimal("1.005"), 2)`, nil, context)
	assertDecimalResult(h.T, `decimal("0.1") + decimal("0.2")`, "0.3")
	assertDecimalResult(h.T, `round(decimal("1.005"), 2)`, "1.01")
	assertDecimalResult(h.T, `bankersRound(decimal("1.005"), 2)`, "1")
}

func assertDecimalResult(t *testing.T, expression string, expected string) {
	t.Helper()
	result, err := sel.Evaluate(nil, expression, nil)
	require.NoError(t, err)
	require.Equal(t, sel.ValueTypeDecimal, result.Type)
	actual, ok := result.Value.(sel.Decimal)
	require.True(t, ok)
	expectedDecimal, err := sel.NewDecimalFromString(expected)
	require.NoError(t, err)
	require.Zero(t, actual.Cmp(expectedDecimal), "expression=%s", expression)
}
