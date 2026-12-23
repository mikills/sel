package sel

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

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
		`dateDiff(credit.score, application.date)`,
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

func TestSchemaAllowsSkippedExpressions(t *testing.T) {
	schema := &Schema{Fields: map[string]SchemaField{"name": {Type: ValueTypeString}, "flag": {Type: ValueTypeBool}}}
	vars := map[string]Value{"name": {Type: ValueTypeString, Value: "abc"}, "flag": {Type: ValueTypeBool, Value: true}}
	for _, expr := range []string{
		"IF flag THEN 1 ELSE name * 2", "flag OR -name", "FALSE AND name % 2",
		`get({"x": 1}, "x", len(2))`, "map([], -name)", "IF TRUE THEN 1 ELSE -name",
	} {
		t.Run(expr, func(t *testing.T) {
			p, err := CompileWithSchema(expr, schema)
			require.NoError(t, err)
			_, err = p.Evaluate(vars)
			require.NoError(t, err)
		})
	}
}

func TestSchemaOperatorAndLengthTypes(t *testing.T) {
	schema := &Schema{Fields: map[string]SchemaField{
		"name": {Type: ValueTypeString}, "amount": {Type: ValueTypeDecimal},
		"dynamic": {}, "opaque": {Type: "unknown"}, "items": {Type: ValueTypeArray},
	}}
	for _, expr := range []string{"-name", "name % 2", "2 % name", "len(amount)", "name + 2", "name * 2", "items - 1", "TRUE AND -name", "IF TRUE THEN -name ELSE 1"} {
		t.Run(expr, func(t *testing.T) {
			_, err := CompileWithSchema(expr, schema)
			var errs ValidationErrors
			require.ErrorAs(t, err, &errs)
			require.Equal(t, CodeTypeMismatch, errs[0].Code)
		})
	}
	for _, expr := range []string{
		"-dynamic", "opaque % 2", "amount % 2", "len(opaque)", "len(items)", "len(name)", "name + name",
		"name * amount", `len(get({}, "x", name))`, `var obj = {"x": 2}; obj.x % 2`, "map(items, -item)", "fn bad(x) { len(1) }; 1",
	} {
		_, err := CompileWithSchema(expr, schema)
		require.NoError(t, err, expr)
	}
}

func TestSchemaObjectAndArrayPaths(t *testing.T) {
	vars := map[string]Value{
		"details": {Type: ValueTypeMap, Value: map[string]any{"rate": int64(7)}},
		"amounts": {Type: ValueTypeArray, Value: []int64{3}},
	}
	for _, fields := range []map[string]SchemaField{
		{"details.rate": {Type: ValueTypeInteger}, "amounts.*": {Type: ValueTypeInteger}},
		{"details": {Type: ValueTypeMap}, "amounts": {Type: ValueTypeArray}},
		{"details": {Type: ValueTypeMap}, "details.rate": {Type: ValueTypeInteger}, "amounts.0": {Type: ValueTypeInteger}},
	} {
		p, err := CompileWithSchema("details.rate + amounts.0", &Schema{Fields: fields})
		require.NoError(t, err)
		got, err := p.Evaluate(vars)
		require.NoError(t, err)
		require.Equal(t, int64(10), got.Value)
	}
}

func TestSchemaRejectsUndeclaredChildren(t *testing.T) {
	schema := &Schema{Fields: map[string]SchemaField{"details": {Type: ValueTypeMap}, "details.rate": {Type: ValueTypeInteger}, "amounts": {Type: ValueTypeArray}}}
	for _, expr := range []string{"details.other", "details.rate.other", "amounts.other"} {
		_, err := CompileWithSchema(expr, schema)
		var errs ValidationErrors
		require.ErrorAs(t, err, &errs)
		require.Equal(t, CodeUnknownVariable, errs[0].Code)
	}
}

func TestBracketIndexDiagnostic(t *testing.T) {
	for _, expr := range []string{"amounts[0]", "var x = amounts[0]; x", "sum(amounts[0])"} {
		_, err := Compile(expr)
		var d DiagnosticError
		require.ErrorAs(t, err, &d)
		require.Equal(t, CodeSyntaxError, d.Code)
		require.Contains(t, d.Message, ".0")
	}
	_, err := Compile("var amounts = [1]; [amounts.0]")
	require.NoError(t, err)
}
