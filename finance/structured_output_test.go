package finance_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/mikills/sel"
	"github.com/mikills/sel/finance"
)

func TestNestedCollectionExpressions(t *testing.T) {
	expression := `
		var ratio = dti(4500, 10000);
		[
			{"kind": "metric", "name": "dti", "value": ratio},
			{"kind": "decision", "payload": decision(IF ratio > percent("43") THEN "REVIEW" ELSE "APPROVE", [{"code": "DTI_CHECK", "value": ratio}], {"dti": ratio})},
			IF ratio > percent("43") THEN {"action": "manual_review"} ELSE {"action": "auto_approve"}
		]
	`

	program, err := finance.NewEngine().Compile(expression)
	require.NoError(t, err)
	result, err := program.Evaluate(nil)
	require.NoError(t, err)
	require.Equal(t, sel.ValueTypeArray, result.Type)

	items, ok := result.Value.([]any)
	require.True(t, ok)
	require.Len(t, items, 3)
}

func TestDecisionPayloadShape(t *testing.T) {
	program, err := finance.NewEngine().
		Compile(`decision("REVIEW", [{"code": "HIGH_DTI"}], {"dti": percent("45")}, [{"type": "manual_review"}])`)
	require.NoError(t, err)
	result, err := program.Evaluate(nil)
	require.NoError(t, err)
	require.Equal(t, sel.ValueTypeMap, result.Type)

	payload, ok := result.Value.(map[string]any)
	require.True(t, ok)
	require.Equal(t, "REVIEW", payload["decision"])
	require.Contains(t, payload, "reasons")
	require.Contains(t, payload, "metrics")
	require.Contains(t, payload, "actions")
}
