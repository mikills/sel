package sim

func runDateConventionsScenario(h *Harness) {
	expression := `
		var start = date("2024-01-31");
		var end = date("2024-03-31");
		var act365 = dayCount(start, end, "ACT/365");
		var act360 = dayCount(start, end, "ACT/360");
		var thirty360 = dayCount(start, end, "30/360");
		decision(
			IF monthsBetween(start, end) >= 1 AND act360 > act365 THEN "APPROVE" ELSE "REVIEW",
			[],
			{"act365": act365, "act360": act360, "thirty360": thirty360, "plusOneMonthYear": year(addMonths(start, 1))}
		)
	`
	context := h.CreditContext()
	h.AssertDeterministic(expression, nil, context)
	h.AssertDecisionPayload(expression, nil, context)
}
