package sel

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTraceMetadata(t *testing.T) {
	schema := &Schema{ID: "credit-v1", Fields: map[string]SchemaField{
		"monthlyDebt":   {Type: ValueTypeDecimal},
		"monthlyIncome": {Type: ValueTypeDecimal},
	}}
	program, err := NewEngine(WithSchema(schema)).Compile(`
		var ratio = dti(monthlyDebt, monthlyIncome);
		decision(IF ratio > percent("43") THEN "REVIEW" ELSE "APPROVE", [], {"dti": ratio})
	`)
	require.NoError(t, err)
	require.NotEmpty(t, program.Metadata().ExpressionHash)
	require.Equal(t, "credit-v1", program.Metadata().SchemaID)

	_, trace, err := program.EvaluateWithTrace(map[string]Value{
		"monthlyDebt":   {Type: ValueTypeDecimal, Value: decimalFromInt(4500)},
		"monthlyIncome": {Type: ValueTypeDecimal, Value: decimalFromInt(10000)},
	})
	require.NoError(t, err)
	require.Equal(t, program.Metadata(), trace.Metadata)
	require.NotEmpty(t, trace.Steps)
	require.True(t, traceHasKind(trace, "variable"))
	require.True(t, traceHasKind(trace, "function"))
	require.True(t, traceHasKind(trace, "branch"))
}

func traceHasKind(trace *EvaluationTrace, kind string) bool {
	for _, step := range trace.Steps {
		if step.Kind == kind {
			return true
		}
	}
	return false
}
