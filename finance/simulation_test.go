package finance_test

import (
	"reflect"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/mikills/sel"
	"github.com/mikills/sel/finance"
)

func TestCreditSimulation(t *testing.T) {
	expression := `
		fn dtiReason(ratio, limit) {
			IF ratio > limit
			THEN {"code": "HIGH_DTI", "value": ratio}
			ELSE {"code": "DTI_OK", "value": ratio}
		};
		var payment = pmt(rate / 12, periods, loanAmount);
		var ratio = dti(existingDebt + payment, monthlyIncome);
		var loss = expectedLoss(pd, lgd, loanAmount);
		decision(
			IF ratio > maxDTI THEN "REVIEW" ELSE "APPROVE",
			[dtiReason(ratio, maxDTI)],
			{"payment": payment, "dti": ratio, "expectedLoss": loss}
		)
	`

	schema := &sel.Schema{ID: "credit-sim-v1", Fields: map[string]sel.SchemaField{
		"rate":          {Type: sel.ValueTypeDecimal},
		"periods":       {Type: sel.ValueTypeInteger},
		"loanAmount":    {Type: sel.ValueTypeDecimal},
		"existingDebt":  {Type: sel.ValueTypeDecimal},
		"monthlyIncome": {Type: sel.ValueTypeDecimal},
		"pd":            {Type: sel.ValueTypeDecimal},
		"lgd":           {Type: sel.ValueTypeDecimal},
		"maxDTI":        {Type: sel.ValueTypeDecimal},
	}}
	program, err := finance.NewEngine(sel.WithSchema(schema), sel.WithLimits(sel.Limits{MaxDepth: 128, MaxCollectionItems: 32})).
		Compile(expression)
	require.NoError(t, err)

	context := map[string]sel.Value{
		"rate":          {Type: sel.ValueTypeDecimal, Value: mustDecimal(t, "0.0825")},
		"periods":       {Type: sel.ValueTypeInteger, Value: int64(60)},
		"loanAmount":    {Type: sel.ValueTypeDecimal, Value: mustDecimal(t, "25000")},
		"existingDebt":  {Type: sel.ValueTypeDecimal, Value: mustDecimal(t, "1200")},
		"monthlyIncome": {Type: sel.ValueTypeDecimal, Value: mustDecimal(t, "9000")},
		"pd":            {Type: sel.ValueTypeDecimal, Value: mustDecimal(t, "0.03")},
		"lgd":           {Type: sel.ValueTypeDecimal, Value: mustDecimal(t, "0.45")},
		"maxDTI":        {Type: sel.ValueTypeDecimal, Value: mustDecimal(t, "0.43")},
	}

	first, err := program.Evaluate(context)
	require.NoError(t, err)
	second, err := program.Evaluate(context)
	require.NoError(t, err)
	require.True(t, reflect.DeepEqual(first, second))
}

func mustDecimal(t *testing.T, value string) sel.Decimal {
	t.Helper()
	decimal, err := sel.NewDecimalFromString(value)
	require.NoError(t, err)
	return decimal
}
