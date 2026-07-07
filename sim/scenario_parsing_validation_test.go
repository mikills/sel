package sim

import (
	"github.com/mikills/sel"
	"github.com/mikills/sel/finance"
	"github.com/stretchr/testify/require"
)

func runParsingValidationScenario(h *Harness) {
	schema := h.CreditSchema()
	context := h.CreditContext()

	validExpressions := []string{
		`var incomeScore: integer = credit.score; incomeScore`,
		`fn payment(rateValue, periodsValue, principalValue) { pmt(rateValue / 12, periodsValue, principalValue) }; payment(rate, periods, loanAmount)`,
		`count(tradelines, utilization(item.balance, item.limit) > percent("80"))`,
		`reduce([1, 2, 3], 0, acc + item)`,
		`{"decision": IF credit.score > 700 THEN "APPROVE" ELSE "REVIEW", "dti": dti(existingDebt, monthlyIncome)}`,
	}
	for _, expression := range validExpressions {
		assertParsesAndValidates(h, expression, schema, context)
	}

	invalidSyntaxExpressions := []string{
		`IF credit.score > 700 THEN`,
		`fn bad(x) { x + }`,
		`decision("APPROVE", [reason(TRUE, "OK")], {"score": credit.score)`,
		`var ratio = dti(existingDebt monthlyIncome)`,
	}
	for _, expression := range invalidSyntaxExpressions {
		h.AssertSyntaxFailure(expression)
	}

	validationFailures := []struct {
		expression string
		code       string
	}{
		{expression: `approval.score + 1`, code: sel.CodeUnknownVariable},
		{expression: `var score: string = credit.score; score`, code: sel.CodeTypeMismatch},
		{expression: `round(decimal("1.23"))`, code: sel.CodeInvalidArgument},
		{expression: `fn add(a, b) { a + b }; add(credit.score)`, code: sel.CodeInvalidArgument},
		{expression: `count(credit.score, item > 700)`, code: sel.CodeTypeMismatch},
		{expression: `item + 1`, code: sel.CodeUnknownVariable},
	}
	for _, failure := range validationFailures {
		_, err := sel.CompileWithSchema(failure.expression, schema)
		h.RequireValidationCode(err, failure.code, "validation failure", failure.expression)
	}
}

func assertParsesAndValidates(h *Harness, expression string, schema *sel.Schema, context map[string]sel.Value) {
	h.T.Helper()
	program, err := finance.NewEngine(sel.WithSchema(schema), sel.WithLimits(defaultLimits())).Compile(expression)
	require.NoError(h.T, err, "seed=%d expression should parse and validate: %s", h.Seed, expression)
	_, err = program.Evaluate(cloneContext(context))
	require.NoError(h.T, err, "seed=%d expression should evaluate after validation: %s", h.Seed, expression)
}
