package sel

import (
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTypedVariableDeclarations(t *testing.T) {
	result, err := Evaluate(nil, `var score: integer = 720; score + 1`, nil)
	require.NoError(t, err)
	require.Equal(t, ValueTypeInteger, result.Type)
	require.Equal(t, int64(721), result.Value)

	result, err = Evaluate(nil, `var amount: money = money("10.00", "USD"); currency(amount)`, nil)
	require.NoError(t, err)
	require.Equal(t, ValueTypeString, result.Type)
	require.Equal(t, "USD", result.Value)
}

func TestTypedVariableRuntimeMismatch(t *testing.T) {
	_, err := Evaluate(nil, `var score: string = 720; score`, nil)
	require.Error(t, err)
	var diagnostic DiagnosticError
	require.True(t, errors.As(err, &diagnostic))
	require.Equal(t, CodeTypeMismatch, diagnostic.Code)
}

func TestTypedVariableSchemaValidation(t *testing.T) {
	schema := &Schema{Fields: map[string]SchemaField{
		"credit.score": {Type: ValueTypeInteger},
	}}
	_, err := CompileWithSchema(`var score: integer = credit.score; score + 1`, schema)
	require.NoError(t, err)

	_, err = CompileWithSchema(`var score: string = credit.score; score`, schema)
	require.Error(t, err)
	var validationErrors ValidationErrors
	require.True(t, errors.As(err, &validationErrors))
	require.Equal(t, CodeTypeMismatch, validationErrors[0].Code)
}

func TestTypedVariableUnknownType(t *testing.T) {
	_, err := Compile(`var score: number = 720; score`)
	require.Error(t, err)
	var diagnostic DiagnosticError
	require.True(t, errors.As(err, &diagnostic))
	require.Equal(t, CodeSyntaxError, diagnostic.Code)
	require.Equal(t, "known value type", diagnostic.Expected)
}

func TestTracedVariableAnnotation(t *testing.T) {
	p, err := Compile("var score: string = input; score")
	require.NoError(t, err)
	vars := map[string]Value{"input": {Type: ValueTypeInteger, Value: int64(720)}}
	_, want := p.Evaluate(vars)
	require.Error(t, want)
	got, trace, err := p.EvaluateWithTrace(vars)
	require.EqualError(t, err, want.Error())
	require.Nil(t, got)
	require.Nil(t, trace.Result)
	require.NotEmpty(t, trace.Steps)
}

func TestAnnotationWidensPlainHostValues(t *testing.T) {
	schema := &Schema{Fields: map[string]SchemaField{"amount": {Type: ValueTypeDecimal}, "due": {Type: ValueTypeDate}, "days": {Type: ValueTypeInteger}, "text": {Type: ValueTypeString}, "moment": {Type: ValueTypeString}}}
	vars := map[string]Value{
		"amount": {Type: ValueTypeInteger, Value: int64(1)}, "days": {Type: ValueTypeInteger, Value: int64(3)},
		"due": {Type: ValueTypeString, Value: "2025-03-22"}, "text": {Type: ValueTypeString, Value: "2025-03-22"},
		"moment": {Type: ValueTypeString, Value: "2025-03-22T23:30:00-05:00"},
	}
	for expression, want := range map[string]string{
		"var x: decimal = amount; x * 2": "2", "var x: decimal = days; x / 2": "1.5",
		"var d: date = due; year(d)":  "2025",
		"var d: date = text; year(d)": "2025",
		"year(due) + month(text)":     "2028", "day(moment)": "22", "day(date(moment))": "22", "dateDiff(2025-03-31, due)": "9",
	} {
		p, err := CompileWithSchema(expression, schema)
		require.NoError(t, err, expression)
		plain, err := p.Evaluate(vars)
		require.NoError(t, err, expression)
		traced, _, err := p.EvaluateWithTrace(vars)
		require.NoError(t, err, expression)
		require.Equal(t, plain, traced)
		require.Equal(t, want, fmt.Sprint(plain.Value), expression)
	}
	p, err := CompileWithSchema("var d: date = due; d", schema)
	require.NoError(t, err)
	_, err = p.Evaluate(map[string]Value{"due": {Type: ValueTypeString, Value: "soon"}})
	require.Error(t, err)

	limited, err := NewEngine(WithLimits(Limits{MaxDecimalBits: 8})).Compile("var d: decimal = 256; d")
	require.NoError(t, err)
	_, err = limited.Evaluate(nil)
	require.Error(t, err)
}
