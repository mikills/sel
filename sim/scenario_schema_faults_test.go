package sim

import "github.com/mikills/sel"

func runSchemaFaultScenario(h *Harness) {
	schema := h.CreditSchema()
	h.AssertSchemaFailure(`dti(applicant.name, monthlyIncome)`, schema, sel.CodeUnknownVariable)
	h.AssertSchemaFailure(`dateDiff(credit.score, application.date)`, schema, sel.CodeTypeMismatch)
	h.AssertSchemaFailure(`decision(credit.score)`, schema, sel.CodeTypeMismatch)
	h.AssertSchemaFailure(`notAFunction(monthlyIncome)`, schema, sel.CodeUnknownFunction)
}
