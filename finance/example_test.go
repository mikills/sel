package finance_test

import (
	"fmt"

	"github.com/mikills/sel"
	"github.com/mikills/sel/finance"
)

func ExampleNewEngine_creditDecision() {
	schema := &sel.Schema{Fields: map[string]sel.SchemaField{
		"credit.score":  {Type: sel.ValueTypeInteger},
		"monthlyDebt":   {Type: sel.ValueTypeDecimal},
		"monthlyIncome": {Type: sel.ValueTypeDecimal},
	}}
	program, _ := finance.NewEngine(sel.WithSchema(schema)).Compile(`
		var ratio: decimal = dti(monthlyDebt, monthlyIncome);
		decision(IF credit.score >= 700 AND ratio <= percent("43") THEN "APPROVE" ELSE "REVIEW")
	`)
	debt, _ := sel.NewDecimalFromString("3000")
	income, _ := sel.NewDecimalFromString("10000")
	result, _ := program.Evaluate(map[string]sel.Value{
		"credit":        {Type: sel.ValueTypeMap, Value: map[string]any{"score": int64(720)}},
		"monthlyDebt":   {Type: sel.ValueTypeDecimal, Value: debt},
		"monthlyIncome": {Type: sel.ValueTypeDecimal, Value: income},
	})
	fmt.Println(result.Value.(map[string]any)["decision"])
	// Output: APPROVE
}

func ExampleProgram_EvaluateWithTrace() {
	schema := &sel.Schema{ID: "example-v1", Fields: map[string]sel.SchemaField{
		"credit.score": {Type: sel.ValueTypeInteger},
	}}
	program, _ := finance.NewEngine(sel.WithSchema(schema)).Compile(`
		var score: integer = credit.score;
		decision(IF score >= 700 THEN "APPROVE" ELSE "REVIEW")
	`)
	_, trace, _ := program.EvaluateWithTrace(map[string]sel.Value{
		"credit": {Type: sel.ValueTypeMap, Value: map[string]any{"score": int64(720)}},
	})
	fmt.Println(trace.Metadata.SchemaID, len(trace.Steps) > 0)
	// Output: example-v1 true
}
