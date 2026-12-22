package sel

import (
	"errors"
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func intVars(pairs map[string]int64) map[string]Value {
	vars := make(map[string]Value, len(pairs))
	for name, value := range pairs {
		vars[name] = Value{Type: ValueTypeInteger, Value: value}
	}
	return vars
}

func floatVars(pairs map[string]float64) map[string]Value {
	vars := make(map[string]Value, len(pairs))
	for name, value := range pairs {
		vars[name] = Value{Type: ValueTypeFloat, Value: value}
	}
	return vars
}

func assertDiagnosticCode(t *testing.T, err error, code string) {
	t.Helper()
	require.Error(t, err)
	var diag DiagnosticError
	require.True(t, errors.As(err, &diag), "expected DiagnosticError, got %T: %v", err, err)
	assert.Equal(t, code, diag.Code)
}

func mustDecimal(t *testing.T, value string) Decimal {
	t.Helper()
	decimal, err := NewDecimalFromString(value)
	require.NoError(t, err)
	return decimal
}

func TestIntOverflow(t *testing.T) {
	overflowCases := []struct {
		name       string
		expression string
		vars       map[string]Value
	}{
		{"addition overflow", "a + b", intVars(map[string]int64{"a": math.MaxInt64, "b": 1})},
		{"addition negative overflow", "a + b", intVars(map[string]int64{"a": math.MinInt64, "b": -1})},
		{"subtraction overflow", "a - b", intVars(map[string]int64{"a": math.MinInt64, "b": 1})},
		{"multiplication overflow", "a * b", intVars(map[string]int64{"a": math.MaxInt64, "b": 2})},
		{"multiplication min times neg one", "a * b", intVars(map[string]int64{"a": math.MinInt64, "b": -1})},
		{"unary minus min int", "-a", intVars(map[string]int64{"a": math.MinInt64})},
	}
	for _, tc := range overflowCases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Evaluate(nil, tc.expression, tc.vars)
			assertDiagnosticCode(t, err, CodeNumericOverflow)
		})
	}

	t.Run("in-range arithmetic still works", func(t *testing.T) {
		result, err := Evaluate(nil, "a * b + 1", intVars(map[string]int64{"a": 1000, "b": 1000}))
		require.NoError(t, err)
		assert.Equal(t, EvaluationResult{Type: ValueTypeInteger, Value: int64(1000001)}, *result)
	})
}

func TestDivision(t *testing.T) {
	t.Run("exact", func(t *testing.T) {
		cases := []struct {
			name       string
			expression string
			expected   string
		}{
			{"seven halves", "7 / 2", "3.5"},
			{"exact integral quotient", "6 / 3", "2"},
			{"one third times three is exactly one", "1 / 3 * 3", "1"},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				result, err := Evaluate(nil, tc.expression, nil)
				require.NoError(t, err)
				assert.Equal(t, ValueTypeDecimal, result.Type)
				decimal, ok := result.Value.(Decimal)
				require.True(t, ok)
				assert.Equal(t, 0, decimal.Cmp(mustDecimal(t, tc.expected)))
			})
		}

		t.Run("float operand keeps float division", func(t *testing.T) {
			result, err := Evaluate(nil, "a / 2", floatVars(map[string]float64{"a": 7.0}))
			require.NoError(t, err)
			assert.Equal(t, EvaluationResult{Type: ValueTypeFloat, Value: 3.5}, *result)
		})

		t.Run("division by zero", func(t *testing.T) {
			_, err := Evaluate(nil, "1 / 0", nil)
			assertDiagnosticCode(t, err, CodeInvalidArgument)
		})
	})

	t.Run("intDiv", func(t *testing.T) {
		t.Run("truncates toward zero", func(t *testing.T) {
			result, err := Evaluate(nil, "intDiv(7, 2)", nil)
			require.NoError(t, err)
			assert.Equal(t, EvaluationResult{Type: ValueTypeInteger, Value: int64(3)}, *result)
		})

		t.Run("division by zero", func(t *testing.T) {
			_, err := Evaluate(nil, "intDiv(1, 0)", nil)
			assertDiagnosticCode(t, err, CodeInvalidArgument)
		})

		t.Run("min int over negative one overflows", func(t *testing.T) {
			_, err := Evaluate(nil, "intDiv(a, b)", intVars(map[string]int64{"a": math.MinInt64, "b": -1}))
			assertDiagnosticCode(t, err, CodeNumericOverflow)
		})

		t.Run("rejects non-integer arguments", func(t *testing.T) {
			_, err := Evaluate(nil, "intDiv(7.0, 2)", nil)
			assertDiagnosticCode(t, err, CodeTypeMismatch)
		})
	})
}

func TestNumericEquality(t *testing.T) {
	boolCases := []struct {
		name       string
		expression string
		expected   bool
	}{
		{"exact division round-trips to integer", "1 / 3 * 3 == 1", true},
		{"non-integral quotient not equal", "7 / 2 == 3", false},
		{"non-integral quotient not-equal is true", "7 / 2 != 3", true},
		{"decimal builtin equals integer", `decimal("3") == 3`, true},
		{"integer equals decimal builtin", `3 == decimal("3")`, true},
		{"decimal not equal integer", `decimal("3.5") != 3`, true},
		{"integer less than decimal", `3 < decimal("3.5")`, true},
		{"decimal greater than integer", `decimal("3.5") > 3`, true},
		{"integer less than or equal decimal", `3 <= decimal("3")`, true},
		{"decimal greater than or equal integer", `decimal("2") >= 3`, false},
	}
	for _, tc := range boolCases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := Evaluate(nil, tc.expression, nil)
			require.NoError(t, err)
			assert.Equal(t, EvaluationResult{Type: ValueTypeBool, Value: tc.expected}, *result)
		})
	}

	// A float never equals a decimal or integer, even when numerically equal:
	// floats enter only from host context.
	strictCases := []string{`f == decimal("3")`, "f == 3"}
	for _, expression := range strictCases {
		t.Run("float stays strict: "+expression, func(t *testing.T) {
			result, err := Evaluate(nil, expression, floatVars(map[string]float64{"f": 3.0}))
			require.NoError(t, err)
			assert.Equal(t, EvaluationResult{Type: ValueTypeBool, Value: false}, *result)
		})
	}
}

func TestFloatEquality(t *testing.T) {
	floats := floatVars(map[string]float64{"a": 0.1, "b": 0.2, "c": 0.3})
	notEqual, err := Evaluate(nil, "a + b == c", floats)
	require.NoError(t, err)
	assert.Equal(t, EvaluationResult{Type: ValueTypeBool, Value: false}, *notEqual)

	equal, err := Evaluate(nil, "a + b == a + b", floats)
	require.NoError(t, err)
	assert.Equal(t, EvaluationResult{Type: ValueTypeBool, Value: true}, *equal)
}

func TestDecimalLiterals(t *testing.T) {
	result, err := Evaluate(nil, "0.1 + 0.2 == 0.3", nil)
	require.NoError(t, err)
	assert.Equal(t, EvaluationResult{Type: ValueTypeBool, Value: true}, *result)

	sum, err := Evaluate(nil, "0.1 + 0.2", nil)
	require.NoError(t, err)
	assert.Equal(t, ValueTypeDecimal, sum.Type)
}

func TestIntegerArgumentDiagnostics(t *testing.T) {
	for _, tc := range []struct{ expr, detail string }{
		{`intDiv("three",2)`, "got string"},
		{`intDiv(3,1.5)`, "got decimal 1.5"},
		{`round(1,"two")`, "got string"},
		{`round(1,1 / 3)`, "got decimal 1/3"},
		{`round(1,0.5)`, "got decimal 0.5"},
	} {
		t.Run(tc.expr, func(t *testing.T) {
			_, err := Evaluate(nil, tc.expr, nil)
			assertDiagnosticCode(t, err, CodeTypeMismatch)
			require.ErrorContains(t, err, tc.detail)
		})
	}
	_, err := IntArg([]Value{{Type: ValueTypeFloat, Value: 1.25}}, 0, "periods")
	assertDiagnosticCode(t, err, CodeTypeMismatch)
	require.ErrorContains(t, err, "got float 1.25")
}

func TestExactAverageAndMixedDecimal(t *testing.T) {
	vars := floatVars(map[string]float64{"f": 1.5, "tenth": 0.1, "inf": math.Inf(1)})
	for expr, want := range map[string]string{
		"-avg([1,2])": "-1.5", "avg([1,2]) * 1.5": "2.25", "avg([1,0,0]) * 3.0": "1",
		"avg([9223372036854775807,9223372036854775806])": "9223372036854775806.5",
		"f * 1.5": "2.25", "1.5 / f": "1", "avg([f, 2.5])": "2",
		"tenth + 0.0": "0.1000000000000000055511151231257827021181583404541015625",
	} {
		t.Run(expr, func(t *testing.T) {
			got, err := Evaluate(nil, expr, vars)
			require.NoError(t, err)
			require.Equal(t, ValueTypeDecimal, got.Type)
			require.Zero(t, got.Value.(Decimal).Cmp(mustDecimal(t, want)))
		})
	}
	for _, expr := range []string{"f < 2.0", "1.0 <= f", "len(sort([f, 2.5])) == 2"} {
		got, err := Evaluate(nil, expr, vars)
		require.NoError(t, err)
		require.Equal(t, true, got.Value)
	}
	for _, expr := range []string{`money(1,"USD") * f`, `f < money(1,"USD")`, `money(1,"USD") + money(1,"EUR")`, "inf + 0.5", "sum([inf, 1.0])"} {
		_, err := Evaluate(nil, expr, vars)
		require.Error(t, err, expr)
	}
}
