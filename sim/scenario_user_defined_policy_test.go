package sim

func runUserDefinedPolicyScenario(h *Harness) {
	expression := `
		fn riskDecision(score, pdValue) {
			IF score < 620 OR pdValue > percent("7") THEN "REVIEW" ELSE "APPROVE"
		};
		fn riskReason(score, pdValue) {
			IF score < 620 OR pdValue > percent("7")
			THEN {"code": "RISK_REVIEW", "score": score, "pd": pdValue}
			ELSE {"code": "RISK_OK", "score": score, "pd": pdValue}
		};
		decision(riskDecision(credit.score, pd), [riskReason(credit.score, pd)], {"score": credit.score, "pd": pd})
	`
	schema := h.CreditSchema()
	context := h.CreditContext()
	h.AssertDeterministic(expression, schema, context)
	h.AssertDecisionPayload(expression, schema, context)
}
