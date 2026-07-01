package sim

func runCollectionDecisionScenario(h *Harness) {
	expression := `
		var highUtilization = count(tradelines, utilization(item.balance, item.limit) > percent("80"));
		decision(
			IF highUtilization > 2 THEN "REVIEW" ELSE "APPROVE",
			[reason(highUtilization > 2, "HIGH_UTILIZATION", "Too many high-utilization tradelines")],
			{"highUtilizationTradelines": highUtilization, "tradelineCount": len(tradelines)}
		)
	`
	schema := h.CreditSchema()
	context := h.CreditContext()
	h.AssertDeterministic(expression, schema, context)
	h.AssertDecisionPayload(expression, schema, context)
}
