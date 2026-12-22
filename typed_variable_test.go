package sel

import (
	"errors"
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
