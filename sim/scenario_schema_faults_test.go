package sim

import "github.com/mikills/sel"

func runSchemaFaultScenario(h *Harness) {
	schema := h.CreditSchema()
	h.AssertSchemaFailure(`dti(applicant.name, monthlyIncome)`, schema, sel.CodeUnknownVariable)
	h.AssertSchemaFailure(`dateDiff(credit.score, application.date)`, schema, sel.CodeTypeMismatch)
	h.AssertSchemaFailure(`dti(monthlyIncome)`, schema, sel.CodeInvalidArgument)
	h.AssertSchemaFailure(`notAFunction(monthlyIncome)`, schema, sel.CodeUnknownFunction)
}
