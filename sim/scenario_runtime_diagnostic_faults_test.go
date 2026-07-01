package sim

import "github.com/mikills/sel"

func runRuntimeDiagnosticFaultScenario(h *Harness) {
	context := h.CreditContext()
	h.AssertRuntimeDiagnostic(`applicant.name`, context, sel.CodeUnknownVariable)
	h.AssertRuntimeDiagnostic(`TRUE - 1`, context, sel.CodeTypeMismatch)
	h.AssertRuntimeDiagnostic(`monthsBetween(date("2024-01-01"))`, context, sel.CodeInvalidArgument)
}
