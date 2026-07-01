package sim

import "github.com/mikills/sel"

func runResourceLimitScenario(h *Harness) {
	context := h.CreditContext()
	context["numbers"] = sel.Value{Type: sel.ValueTypeArray, Value: []any{int64(1), int64(2), int64(3), int64(4)}}
	h.AssertLimitFailure(`[1, 2, 3, 4]`, context, sel.Limits{MaxCollectionItems: 3})
	h.AssertLimitFailure(`sum(numbers)`, context, sel.Limits{MaxCollectionItems: 1})
	h.AssertLimitFailure(`((((monthlyIncome))))`, context, sel.Limits{MaxDepth: 3})
}
