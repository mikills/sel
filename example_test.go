package sel

import "fmt"

func ExampleEvaluate_basicArithmetic() {
	result, _ := Evaluate(nil, `2 + 3 * 4`, nil)
	fmt.Println(result.Type, result.Value)
	// Output: integer 14
}

func ExampleCompileWithSchema_creditDecision() {
	schema := &Schema{Fields: map[string]SchemaField{
		"credit.score":  {Type: ValueTypeInteger},
		"monthlyDebt":   {Type: ValueTypeDecimal},
		"monthlyIncome": {Type: ValueTypeDecimal},
	}}
	program, _ := CompileWithSchema(`
		var ratio: decimal = dti(monthlyDebt, monthlyIncome);
		decision(IF credit.score >= 700 AND ratio <= percent("43") THEN "APPROVE" ELSE "REVIEW")
	`, schema)
	debt, _ := NewDecimalFromString("3000")
	income, _ := NewDecimalFromString("10000")
	result, _ := program.Evaluate(map[string]Value{
		"credit":        {Type: ValueTypeMap, Value: map[string]any{"score": int64(720)}},
		"monthlyDebt":   {Type: ValueTypeDecimal, Value: debt},
		"monthlyIncome": {Type: ValueTypeDecimal, Value: income},
	})
	fmt.Println(result.Value.(map[string]any)["decision"])
	// Output: APPROVE
}

func Example_typedVariable() {
	result, _ := Evaluate(nil, `var score: integer = 720; score + 1`, nil)
	fmt.Println(result.Value)
	// Output: 721
}

func Example_userDefinedFunction() {
	result, _ := Evaluate(nil, `
		fn addOne(x) { x + 1 };
		addOne(41)
	`, nil)
	fmt.Println(result.Value)
	// Output: 42
}

func ExampleProgram_EvaluateWithTrace() {
	schema := &Schema{ID: "example-v1", Fields: map[string]SchemaField{
		"credit.score": {Type: ValueTypeInteger},
	}}
	program, _ := NewEngine(WithSchema(schema)).Compile(`
		var score: integer = credit.score;
		decision(IF score >= 700 THEN "APPROVE" ELSE "REVIEW")
	`)
	_, trace, _ := program.EvaluateWithTrace(map[string]Value{
		"credit": {Type: ValueTypeMap, Value: map[string]any{"score": int64(720)}},
	})
	fmt.Println(trace.Metadata.SchemaID, len(trace.Steps) > 0)
	// Output: example-v1 true
}
