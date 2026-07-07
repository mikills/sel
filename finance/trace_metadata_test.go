package finance_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/mikills/sel"
	"github.com/mikills/sel/finance"
)

func TestTraceMetadata(t *testing.T) {
	schema := &sel.Schema{ID: "credit-v1", Fields: map[string]sel.SchemaField{
		"monthlyDebt":   {Type: sel.ValueTypeDecimal},
		"monthlyIncome": {Type: sel.ValueTypeDecimal},
	}}
	program, err := finance.NewEngine(sel.WithSchema(schema)).Compile(`
		var ratio = dti(monthlyDebt, monthlyIncome);
		decision(IF ratio > percent("43") THEN "REVIEW" ELSE "APPROVE", [], {"dti": ratio})
	`)
	require.NoError(t, err)
	require.NotEmpty(t, program.Metadata().ExpressionHash)
	require.Equal(t, "credit-v1", program.Metadata().SchemaID)

	_, trace, err := program.EvaluateWithTrace(map[string]sel.Value{
		"monthlyDebt":   {Type: sel.ValueTypeDecimal, Value: mustDecimal(t, "4500")},
		"monthlyIncome": {Type: sel.ValueTypeDecimal, Value: mustDecimal(t, "10000")},
	})
	require.NoError(t, err)
	require.Equal(t, program.Metadata(), trace.Metadata)
	require.NotEmpty(t, trace.Steps)
	require.True(t, traceHasKind(trace, "variable"))
	require.True(t, traceHasKind(trace, "function"))
	require.True(t, traceHasKind(trace, "branch"))
}

func traceHasKind(trace *sel.EvaluationTrace, kind string) bool {
	for _, step := range trace.Steps {
		if step.Kind == kind {
			return true
		}
	}
	return false
}
