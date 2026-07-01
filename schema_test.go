package sel

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSchemaValidPaths(t *testing.T) {
	schema := &Schema{Fields: map[string]SchemaField{
		"income.monthly":         {Type: ValueTypeDecimal, Description: "Monthly income"},
		"debt.monthly":           {Type: ValueTypeDecimal, Description: "Monthly debt"},
		"credit.score":           {Type: ValueTypeInteger, Description: "Credit score"},
		"orders.*.total":         {Type: ValueTypeMoney, Description: "Order total"},
		"application.loanAmount": {Type: ValueTypeMoney, Description: "Requested loan amount"},
	}}

	_, err := CompileWithSchema(`
		fn ratio(debt, income) { dti(debt, income) };
		var scoreBand = riskGrade(credit.score);
		{"dti": ratio(debt.monthly, income.monthly), "firstOrder": orders.0.total, "band": scoreBand}
	`, schema)
	require.NoError(t, err)
}

func TestSchemaUnknownVariable(t *testing.T) {
	schema := &Schema{Fields: map[string]SchemaField{
		"income.monthly": {Type: ValueTypeDecimal},
	}}

	_, err := CompileWithSchema(`income.annual + 1`, schema)
	require.Error(t, err)

	var validationErrors ValidationErrors
	require.True(t, errors.As(err, &validationErrors))
	require.Equal(t, CodeUnknownVariable, validationErrors[0].Code)
	require.Equal(t, "income.annual", validationErrors[0].Path)
}

func TestSchemaFunctionErrors(t *testing.T) {
	schema := &Schema{Fields: map[string]SchemaField{"x": {Type: ValueTypeInteger}}}

	_, err := CompileWithSchema(`notAFunction(x)`, schema)
	require.Error(t, err)
	var validationErrors ValidationErrors
	require.True(t, errors.As(err, &validationErrors))
	require.Equal(t, CodeUnknownFunction, validationErrors[0].Code)

	_, err = CompileWithSchema(`round(decimal("1.23"))`, schema)
	require.Error(t, err)
	require.True(t, errors.As(err, &validationErrors))
	require.Equal(t, CodeInvalidArgument, validationErrors[0].Code)
}

func TestSchemaUserFunctionArity(t *testing.T) {
	_, err := CompileWithSchema(`fn add(a, b) { a + b }; add(1)`, &Schema{})
	require.Error(t, err)

	var validationErrors ValidationErrors
	require.True(t, errors.As(err, &validationErrors))
	require.Equal(t, CodeInvalidArgument, validationErrors[0].Code)
}

func TestSchemaCollectionScope(t *testing.T) {
	schema := &Schema{Fields: map[string]SchemaField{
		"scores": {Type: ValueTypeArray},
	}}

	_, err := CompileWithSchema(`count(scores, item > 700 AND index >= 0)`, schema)
	require.NoError(t, err)

	_, err = CompileWithSchema(`reduce(scores, 0, acc + item)`, schema)
	require.NoError(t, err)
}

func TestSchemaTypeMismatch(t *testing.T) {
	schema := &Schema{Fields: map[string]SchemaField{
		"income.monthly":   {Type: ValueTypeDecimal},
		"applicant.name":   {Type: ValueTypeString},
		"credit.score":     {Type: ValueTypeInteger},
		"application.date": {Type: ValueTypeDate},
		"scores":           {Type: ValueTypeArray},
	}}

	tests := []string{
		`dti(applicant.name, income.monthly)`,
		`dateDiff(credit.score, application.date)`,
		`decision(credit.score)`,
		`count(credit.score, item > 700)`,
	}

	for _, expression := range tests {
		t.Run(expression, func(t *testing.T) {
			_, err := CompileWithSchema(expression, schema)
			require.Error(t, err)

			var validationErrors ValidationErrors
			require.True(t, errors.As(err, &validationErrors))
			require.Equal(t, CodeTypeMismatch, validationErrors[0].Code)
		})
	}
}
