package finance_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/mikills/sel"
	"github.com/mikills/sel/finance"
)

func TestSchemaValidPaths(t *testing.T) {
	schema := &sel.Schema{Fields: map[string]sel.SchemaField{
		"income.monthly":         {Type: sel.ValueTypeDecimal, Description: "Monthly income"},
		"debt.monthly":           {Type: sel.ValueTypeDecimal, Description: "Monthly debt"},
		"credit.score":           {Type: sel.ValueTypeInteger, Description: "Credit score"},
		"orders.*.total":         {Type: sel.ValueTypeMoney, Description: "Order total"},
		"application.loanAmount": {Type: sel.ValueTypeMoney, Description: "Requested loan amount"},
	}}

	_, err := finance.NewEngine(sel.WithSchema(schema)).Compile(`
		fn ratio(debt, income) { dti(debt, income) };
		var scoreBand = riskGrade(credit.score);
		{"dti": ratio(debt.monthly, income.monthly), "firstOrder": orders.0.total, "band": scoreBand}
	`)
	require.NoError(t, err)
}

// Registered finance functions get arity + return-type schema validation only,
// not per-argument type validation. A wrong-arity call therefore surfaces as
// CodeInvalidArgument at compile time.
func TestSchemaFinanceFunctionArity(t *testing.T) {
	schema := &sel.Schema{Fields: map[string]sel.SchemaField{
		"income.monthly": {Type: sel.ValueTypeDecimal},
	}}

	_, err := finance.NewEngine(sel.WithSchema(schema)).Compile(`dti(income.monthly)`)
	require.Error(t, err)

	var validationErrors sel.ValidationErrors
	require.True(t, errors.As(err, &validationErrors))
	require.Equal(t, sel.CodeInvalidArgument, validationErrors[0].Code)
}
