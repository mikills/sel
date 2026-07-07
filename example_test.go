package sel

import "fmt"

func ExampleEvaluate_basicArithmetic() {
	result, _ := Evaluate(nil, `2 + 3 * 4`, nil)
	fmt.Println(result.Type, result.Value)
	// Output: integer 14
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
