package sel

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLimitsCompileFailures(t *testing.T) {
	tests := []struct {
		name       string
		expression string
		limits     Limits
	}{
		{"length", `1 + 2`, Limits{MaxExpressionLength: 3}},
		{"depth", `((((1))))`, Limits{MaxDepth: 3}},
		{"literal collection", `[1, 2, 3]`, Limits{MaxCollectionItems: 2}},
		{"estimated steps", `1 + 2 + 3`, Limits{MaxEvaluationSteps: 2}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewEngine(WithLimits(tt.limits)).Compile(tt.expression)
			require.Error(t, err)
			var limitErr LimitError
			require.True(t, errors.As(err, &limitErr))
			require.Equal(t, CodeLimitExceeded, limitErr.Code)
		})
	}
}

func TestLimitsRuntimeCollectionCap(t *testing.T) {
	program, err := NewEngine(WithLimits(Limits{MaxCollectionItems: 2})).Compile(`sum(numbers)`)
	require.NoError(t, err)

	_, err = program.Evaluate(map[string]Value{
		"numbers": {Type: ValueTypeArray, Value: []any{int64(1), int64(2), int64(3)}},
	})
	require.Error(t, err)

	var limitErr LimitError
	require.True(t, errors.As(err, &limitErr))
	require.Equal(t, CodeLimitExceeded, limitErr.Code)
}

func TestLimitsTraceCap(t *testing.T) {
	program, err := NewEngine(WithLimits(Limits{MaxTraceSteps: 2})).Compile(`var x = 1; var y = x + 1; y + 1`)
	require.NoError(t, err)

	_, trace, err := program.EvaluateWithTrace(nil)
	require.NoError(t, err)
	require.Len(t, trace.Steps, 2)
}
