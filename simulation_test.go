package sel

import (
	"reflect"
	"testing"

	"github.com/stretchr/testify/require"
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

	schema := &Schema{ID: "credit-sim-v1", Fields: map[string]SchemaField{
		"rate":          {Type: ValueTypeDecimal},
		"periods":       {Type: ValueTypeInteger},
		"loanAmount":    {Type: ValueTypeDecimal},
		"existingDebt":  {Type: ValueTypeDecimal},
		"monthlyIncome": {Type: ValueTypeDecimal},
		"pd":            {Type: ValueTypeDecimal},
		"lgd":           {Type: ValueTypeDecimal},
		"maxDTI":        {Type: ValueTypeDecimal},
	}}
	program, err := NewEngine(WithSchema(schema), WithLimits(Limits{MaxDepth: 128, MaxCollectionItems: 32})).Compile(expression)
	require.NoError(t, err)

	context := map[string]Value{
		"rate":          {Type: ValueTypeDecimal, Value: mustDecimal(t, "0.0825")},
		"periods":       {Type: ValueTypeInteger, Value: int64(60)},
		"loanAmount":    {Type: ValueTypeDecimal, Value: mustDecimal(t, "25000")},
		"existingDebt":  {Type: ValueTypeDecimal, Value: mustDecimal(t, "1200")},
		"monthlyIncome": {Type: ValueTypeDecimal, Value: mustDecimal(t, "9000")},
		"pd":            {Type: ValueTypeDecimal, Value: mustDecimal(t, "0.03")},
		"lgd":           {Type: ValueTypeDecimal, Value: mustDecimal(t, "0.45")},
		"maxDTI":        {Type: ValueTypeDecimal, Value: mustDecimal(t, "0.43")},
	}

	first, err := program.Evaluate(context)
	require.NoError(t, err)
	second, err := program.Evaluate(context)
	require.NoError(t, err)
	require.True(t, reflect.DeepEqual(first, second))
}

func mustDecimal(t *testing.T, value string) Decimal {
	t.Helper()
	decimal, err := NewDecimalFromString(value)
	require.NoError(t, err)
	return decimal
}
