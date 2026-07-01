package sim

import (
	"fmt"
	"testing"
)

type Scenario struct {
	Name string
	Run  func(*Harness)
}

func Scenarios() []Scenario {
	return []Scenario{
		{Name: "credit_decision", Run: runCreditDecisionScenario},
		{Name: "user_defined_policy", Run: runUserDefinedPolicyScenario},
		{Name: "collection_decision", Run: runCollectionDecisionScenario},
		{Name: "schema_faults", Run: runSchemaFaultScenario},
		{Name: "parsing_validation", Run: runParsingValidationScenario},
		{Name: "resource_limit_faults", Run: runResourceLimitScenario},
		{Name: "money_currency_safety", Run: runMoneyCurrencySafetyScenario},
		{Name: "decimal_exactness", Run: runDecimalExactnessScenario},
		{Name: "trace_replay_metadata", Run: runTraceReplayMetadataScenario},
		{Name: "date_conventions", Run: runDateConventionsScenario},
		{Name: "runtime_diagnostic_faults", Run: runRuntimeDiagnosticFaultScenario},
	}
}

func TestSimulationScenarios(t *testing.T) {
	for _, scenario := range Scenarios() {
		for _, seed := range FixedSeeds() {
			t.Run(fmt.Sprintf("%s/seed_%d", scenario.Name, seed), func(t *testing.T) {
				scenario.Run(NewHarness(t, seed))
			})
		}
	}
}
