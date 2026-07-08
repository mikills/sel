package sim

import (
	"fmt"
	"maps"
	"math/rand"
	"testing"

	"github.com/mikills/sel"
	"github.com/mikills/sel/finance"
	"github.com/stretchr/testify/require"
)

type Harness struct {
	T    *testing.T
	Seed int64
	Rand *rand.Rand
}

func NewHarness(t *testing.T, seed int64) *Harness {
	t.Helper()
	return &Harness{T: t, Seed: seed, Rand: rand.New(rand.NewSource(seed))}
}

func FixedSeeds() []int64 {
	return []int64{1, 2, 3, 7, 42, 99, 2024}
}

func (h *Harness) CreditSchema() *sel.Schema {
	return &sel.Schema{ID: fmt.Sprintf("credit-sim-%d", h.Seed), Fields: map[string]sel.SchemaField{
		"rate":               {Type: sel.ValueTypeDecimal, Description: "Nominal annual rate"},
		"periods":            {Type: sel.ValueTypeInteger, Description: "Loan periods"},
		"loanAmount":         {Type: sel.ValueTypeDecimal, Description: "Requested loan amount"},
		"existingDebt":       {Type: sel.ValueTypeDecimal, Description: "Existing monthly debt"},
		"monthlyIncome":      {Type: sel.ValueTypeDecimal, Description: "Monthly income"},
		"pd":                 {Type: sel.ValueTypeDecimal, Description: "Probability of default"},
		"lgd":                {Type: sel.ValueTypeDecimal, Description: "Loss given default"},
		"maxDTI":             {Type: sel.ValueTypeDecimal, Description: "Maximum DTI"},
		"credit.score":       {Type: sel.ValueTypeInteger, Description: "Credit score"},
		"tradelines":         {Type: sel.ValueTypeArray, Description: "Tradeline records"},
		"tradelines.*.limit": {Type: sel.ValueTypeDecimal, Description: "Tradeline limit"},
	}}
}

func (h *Harness) CreditContext() map[string]sel.Value {
	loanAmount := h.decimalRange(5_000, 80_000)
	income := h.decimalRange(3_000, 20_000)
	debt := h.decimalRange(250, 6_000)
	return map[string]sel.Value{
		"rate":          {Type: sel.ValueTypeDecimal, Value: h.decimalString("0.%04d", h.Rand.Intn(2000)+100)},
		"periods":       {Type: sel.ValueTypeInteger, Value: int64([]int{12, 24, 36, 48, 60, 72}[h.Rand.Intn(6)])},
		"loanAmount":    {Type: sel.ValueTypeDecimal, Value: loanAmount},
		"existingDebt":  {Type: sel.ValueTypeDecimal, Value: debt},
		"monthlyIncome": {Type: sel.ValueTypeDecimal, Value: income},
		"pd":            {Type: sel.ValueTypeDecimal, Value: h.decimalString("0.%04d", h.Rand.Intn(800)+1)},
		"lgd":           {Type: sel.ValueTypeDecimal, Value: h.decimalString("0.%04d", h.Rand.Intn(6000)+1000)},
		"maxDTI":        {Type: sel.ValueTypeDecimal, Value: h.decimalString("0.%04d", h.Rand.Intn(1000)+3500)},
		"credit": {Type: sel.ValueTypeMap, Value: map[string]any{
			"score": int64(h.Rand.Intn(351) + 500),
		}},
		"tradelines": {Type: sel.ValueTypeArray, Value: h.tradelines()},
	}
}

func (h *Harness) AssertDeterministic(expression string, schema *sel.Schema, context map[string]sel.Value) {
	h.T.Helper()
	program, err := finance.NewEngine(sel.WithSchema(schema), sel.WithLimits(defaultLimits())).Compile(expression)
	require.NoError(h.T, err, "seed=%d compile failed\nexpression=%s", h.Seed, expression)

	first, err := program.Evaluate(cloneContext(context))
	require.NoError(h.T, err, "seed=%d first evaluate failed\nexpression=%s", h.Seed, expression)
	second, err := program.Evaluate(cloneContext(context))
	require.NoError(h.T, err, "seed=%d second evaluate failed\nexpression=%s", h.Seed, expression)
	require.Equal(h.T, first, second, "seed=%d non-deterministic result\nexpression=%s", h.Seed, expression)
}

func (h *Harness) AssertDecisionPayload(expression string, schema *sel.Schema, context map[string]sel.Value) {
	h.T.Helper()
	program, err := finance.NewEngine(sel.WithSchema(schema), sel.WithLimits(defaultLimits())).Compile(expression)
	require.NoError(h.T, err, "seed=%d compile failed\nexpression=%s", h.Seed, expression)

	result, err := program.Evaluate(cloneContext(context))
	require.NoError(h.T, err, "seed=%d evaluate failed\nexpression=%s", h.Seed, expression)
	require.Equal(h.T, sel.ValueTypeMap, result.Type, "seed=%d expected decision map", h.Seed)
	payload, ok := result.Value.(map[string]any)
	require.True(h.T, ok, "seed=%d expected map payload, got %#v", h.Seed, result.Value)
	_, ok = payload["decision"].(string)
	require.True(h.T, ok, "seed=%d decision payload missing string decision: %#v", h.Seed, payload)
}

func (h *Harness) AssertSchemaFailure(expression string, schema *sel.Schema, code string) {
	h.T.Helper()
	_, err := finance.NewEngine(sel.WithSchema(schema)).Compile(expression)
	h.RequireValidationCode(err, code, "schema failure", expression)
}

func (h *Harness) RequireValidationCode(err error, code, label, expression string) {
	h.T.Helper()
	require.Error(h.T, err, "seed=%d expected %s code=%s expression=%s", h.Seed, label, code, expression)
	var validationErrors sel.ValidationErrors
	require.ErrorAs(h.T, err, &validationErrors, "seed=%d expected validation errors", h.Seed)
	require.NotEmpty(h.T, validationErrors, "seed=%d expected validation errors", h.Seed)
	require.Equal(h.T, code, validationErrors[0].Code, "seed=%d err=%v", h.Seed, err)
}

func (h *Harness) AssertSyntaxFailure(expression string) {
	h.T.Helper()
	_, err := sel.Compile(expression)
	require.Error(h.T, err, "seed=%d expected syntax failure expression=%s", h.Seed, expression)
	var diagnostic sel.DiagnosticError
	require.ErrorAs(h.T, err, &diagnostic, "seed=%d expected structured syntax diagnostic", h.Seed)
	require.Equal(h.T, sel.CodeSyntaxError, diagnostic.Code, "seed=%d err=%v", h.Seed, err)
	require.Positive(h.T, diagnostic.Line, "seed=%d expected syntax line", h.Seed)
	require.Positive(h.T, diagnostic.Column, "seed=%d expected syntax column", h.Seed)
	require.NotEmpty(h.T, diagnostic.Unexpected, "seed=%d expected unexpected token context", h.Seed)
	require.NotEmpty(h.T, diagnostic.Expected, "seed=%d expected expected-token context", h.Seed)
}

func (h *Harness) AssertRuntimeDiagnostic(expression string, context map[string]sel.Value, code string) {
	h.T.Helper()
	program, err := finance.NewEngine(sel.WithLimits(defaultLimits())).Compile(expression)
	require.NoError(h.T, err, "seed=%d compile failed\nexpression=%s", h.Seed, expression)
	_, err = program.Evaluate(cloneContext(context))
	require.Error(h.T, err, "seed=%d expected runtime diagnostic code=%s expression=%s", h.Seed, code, expression)
	var diagnostic sel.DiagnosticError
	require.ErrorAs(h.T, err, &diagnostic, "seed=%d expected diagnostic error, got %T %v", h.Seed, err, err)
	require.Equal(h.T, code, diagnostic.Code, "seed=%d err=%v", h.Seed, err)
}

func (h *Harness) AssertLimitFailure(expression string, context map[string]sel.Value, limits sel.Limits) {
	h.T.Helper()
	program, err := finance.NewEngine(sel.WithLimits(limits)).Compile(expression)
	if err == nil {
		_, err = program.Evaluate(cloneContext(context))
	}
	require.Error(h.T, err, "seed=%d expected limit failure expression=%s", h.Seed, expression)
	var limitErr sel.LimitError
	require.ErrorAs(h.T, err, &limitErr, "seed=%d expected limit error, got %T %v", h.Seed, err, err)
	require.Equal(h.T, sel.CodeLimitExceeded, limitErr.Code, "seed=%d err=%v", h.Seed, err)
}

func (h *Harness) AssertTraceReplay(expression string, schema *sel.Schema, context map[string]sel.Value) {
	h.T.Helper()
	program, err := finance.NewEngine(sel.WithSchema(schema), sel.WithLimits(defaultLimits())).Compile(expression)
	require.NoError(h.T, err, "seed=%d compile failed\nexpression=%s", h.Seed, expression)
	result, trace, err := program.EvaluateWithTrace(cloneContext(context))
	require.NoError(h.T, err, "seed=%d trace evaluate failed\nexpression=%s", h.Seed, expression)
	require.NotNil(h.T, result, "seed=%d expected trace result", h.Seed)
	require.NotNil(h.T, trace, "seed=%d expected trace", h.Seed)
	require.NotEmpty(h.T, trace.Steps, "seed=%d expected trace steps", h.Seed)
	require.Equal(
		h.T,
		program.Metadata(),
		trace.Metadata,
		"seed=%d trace metadata should match program metadata",
		h.Seed,
	)
	require.NotEmpty(h.T, trace.Metadata.ExpressionHash, "seed=%d expected expression hash", h.Seed)
	require.NotEmpty(h.T, trace.Metadata.SchemaHash, "seed=%d expected schema hash", h.Seed)
	require.NotEmpty(h.T, trace.Metadata.FunctionSetHash, "seed=%d expected function-set hash", h.Seed)
}

func defaultLimits() sel.Limits {
	return sel.Limits{
		MaxExpressionLength: 8_192,
		MaxDepth:            128,
		MaxCollectionItems:  256,
		MaxEvaluationSteps:  2_048,
		MaxTraceSteps:       512,
	}
}

func cloneContext(context map[string]sel.Value) map[string]sel.Value {
	copy := make(map[string]sel.Value, len(context))
	maps.Copy(copy, context)
	return copy
}

func (h *Harness) decimalRange(min, max int) sel.Decimal {
	return h.decimalString("%d", h.Rand.Intn(max-min+1)+min)
}

func (h *Harness) decimalString(format string, args ...any) sel.Decimal {
	h.T.Helper()
	decimal, err := sel.NewDecimalFromString(fmt.Sprintf(format, args...))
	require.NoError(h.T, err, "seed=%d invalid generated decimal", h.Seed)
	return decimal
}

func (h *Harness) tradelines() []any {
	count := h.Rand.Intn(8) + 1
	items := make([]any, 0, count)
	for range count {
		items = append(items, map[string]any{
			"balance": int64(h.Rand.Intn(10_000)),
			"limit":   int64(h.Rand.Intn(20_000) + 1_000),
		})
	}
	return items
}
