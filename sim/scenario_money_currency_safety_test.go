package sim

import "github.com/mikills/sel"

func runMoneyCurrencySafetyScenario(h *Harness) {
	context := h.CreditContext()
	expression := `
		var principal = money("1000.00", "USD");
		var fee = money("25.25", "USD");
		var tax = decimal("0.0825");
		decision(
			"APPROVE",
			[],
			{"total": round((principal + fee) * (decimal("1") + tax), 2), "currency": currency(principal)}
		)
	`
	h.AssertDeterministic(expression, nil, context)
	h.AssertDecisionPayload(expression, nil, context)
	h.AssertRuntimeDiagnostic(`money("1", "USD") + money("1", "EUR")`, context, sel.CodeCurrencyMismatch)
}
