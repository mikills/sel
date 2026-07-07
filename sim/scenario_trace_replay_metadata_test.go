package sim

import (
	"github.com/mikills/sel"
	"github.com/mikills/sel/finance"
	"github.com/stretchr/testify/require"
)

func runTraceReplayMetadataScenario(h *Harness) {
	expression := `
		var payment = pmt(rate / 12, periods, loanAmount);
		decision(IF payment > decimal("0") THEN "APPROVE" ELSE "REVIEW", [], {"payment": payment})
	`
	schema := h.CreditSchema()
	context := h.CreditContext()
	h.AssertTraceReplay(expression, schema, context)

	program, err := finance.NewEngine(sel.WithSchema(schema), sel.WithLimits(defaultLimits())).Compile(expression)
	require.NoError(h.T, err, "seed=%d", h.Seed)
	_, trace, err := program.EvaluateWithTrace(context)
	require.NoError(h.T, err, "seed=%d", h.Seed)
	require.True(h.T, traceContainsKind(trace, "variable"), "seed=%d expected variable trace step", h.Seed)
	require.True(h.T, traceContainsKind(trace, "function"), "seed=%d expected function trace step", h.Seed)
	require.True(h.T, traceContainsKind(trace, "branch"), "seed=%d expected branch trace step", h.Seed)
}

func traceContainsKind(trace *sel.EvaluationTrace, kind string) bool {
	for _, step := range trace.Steps {
		if step.Kind == kind {
			return true
		}
	}
	return false
}
