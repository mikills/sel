package finance_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mikills/sel"
	"github.com/mikills/sel/finance"
)

func floatVars(pairs map[string]float64) map[string]sel.Value {
	vars := make(map[string]sel.Value, len(pairs))
	for name, value := range pairs {
		vars[name] = sel.Value{Type: sel.ValueTypeFloat, Value: value}
	}
	return vars
}

func assertDiagnosticCode(t *testing.T, err error, code string) {
	t.Helper()
	require.Error(t, err)
	var diag sel.DiagnosticError
	require.True(t, errors.As(err, &diag), "expected DiagnosticError, got %T: %v", err, err)
	assert.Equal(t, code, diag.Code)
}

func TestFloatGuards(t *testing.T) {
	cases := []struct {
		name       string
		expression string
		vars       map[string]sel.Value
		code       string
	}{
		{"logit at zero", "logit(0)", nil, sel.CodeInvalidArgument},
		{"logit at one", "logit(1)", nil, sel.CodeInvalidArgument},
		{"log of non-positive", "log(0)", nil, sel.CodeInvalidArgument},
		{"log of negative", "log(-1)", nil, sel.CodeInvalidArgument},
		{"exp overflow", "exp(x)", floatVars(map[string]float64{"x": 1000}), sel.CodeInvalidArgument},
		{"pow nan", "pow(x, y)", floatVars(map[string]float64{"x": -2, "y": 0.5}), sel.CodeInvalidArgument},
		{"pow overflow", "pow(x, y)", floatVars(map[string]float64{"x": 10, "y": 400}), sel.CodeInvalidArgument},
		{
			"float arithmetic overflow",
			"a * b",
			floatVars(map[string]float64{"a": 1e308, "b": 1e10}),
			sel.CodeNumericOverflow,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			program, err := finance.NewEngine().Compile(tc.expression)
			require.NoError(t, err)
			_, err = program.Evaluate(tc.vars)
			assertDiagnosticCode(t, err, tc.code)
		})
	}

	t.Run("finite results still evaluate", func(t *testing.T) {
		program, err := finance.NewEngine().Compile("sigmoid(0)")
		require.NoError(t, err)
		result, err := program.Evaluate(nil)
		require.NoError(t, err)
		assert.Equal(t, sel.ValueTypeDecimal, result.Type)
	})
}
