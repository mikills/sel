package sel

import (
	"fmt"
	"math"
)

const (
	argCountOne   = 1
	argCountTwo   = 2
	argCountThree = argCountOne + argCountTwo
)

func requireArgumentCount(node *FunctionCallNode, functionName string, want int) error {
	if len(node.Arguments) != want {
		return diagnosticError(
			CodeInvalidArgument,
			fmt.Sprintf("%s function requires exactly %d arguments", functionName, want),
		)
	}
	return nil
}

func evaluatedArgument(node *FunctionCallNode, context *evalState, index int) (*EvaluationResult, error) {
	if index < 0 || index >= len(node.Arguments) {
		return nil, fmt.Errorf("argument index %d out of range", index)
	}
	return node.Arguments[index].Evaluate(context)
}

func integerFunctionArgument(node *FunctionCallNode, context *evalState, index int, name string) (int64, error) {
	result, err := evaluatedArgument(node, context, index)
	if err != nil {
		return 0, err
	}
	if result.Type != ValueTypeInteger {
		return 0, diagnosticError(CodeTypeMismatch, fmt.Sprintf("%s must be an integer", name))
	}
	return toInt(result.Value)
}

func decimalResult(value Decimal) *EvaluationResult {
	return newEvaluationResult(ValueTypeDecimal, value)
}

// requireFiniteFloat rejects NaN and infinities so a non-finite float result
// never escapes SEL as a value; it backstops NewDecimalValueFromFloat.
func requireFiniteFloat(value float64) error {
	if math.IsNaN(value) {
		return diagnosticError(
			CodeInvalidArgument,
			"result is undefined (NaN); check function arguments are in a valid domain",
		)
	}
	if math.IsInf(value, 0) {
		return diagnosticError(CodeInvalidArgument, "result overflowed to infinity; check function arguments")
	}
	return nil
}
