package sim

func runCreditDecisionScenario(h *Harness) {
	expression := `
		var payment = pmt(rate / 12, periods, loanAmount);
		var ratio = dti(existingDebt + payment, monthlyIncome);
		var loss = expectedLoss(pd, lgd, loanAmount);
		decision(
			IF ratio > maxDTI THEN "REVIEW" ELSE "APPROVE",
			[reason(ratio > maxDTI, "DTI_CHECK", "Debt-to-income policy check")],
			{"payment": payment, "dti": ratio, "expectedLoss": loss, "grade": riskGrade(credit.score)}
		)
	`
	schema := h.CreditSchema()
	context := h.CreditContext()
	h.AssertDeterministic(expression, schema, context)
	h.AssertDecisionPayload(expression, schema, context)
}
