package sel

import "fmt"

const (
	argCountOne   = 1
	argCountTwo   = 2
	argCountThree = argCountOne + argCountTwo
	argCountFour  = argCountTwo + argCountTwo
)

func requireArgumentCount(node *FunctionCallNode, functionName string, want int) error {
	if len(node.Arguments) != want {
		return diagnosticError(CodeInvalidArgument, fmt.Sprintf("%s function requires exactly %d arguments", functionName, want))
	}
	return nil
}

func requireArgumentRange(node *FunctionCallNode, functionName string, min, max int) error {
	count := len(node.Arguments)
	if count < min || count > max {
		return diagnosticError(CodeInvalidArgument, fmt.Sprintf("%s function requires between %d and %d arguments", functionName, min, max))
	}
	return nil
}

func evaluatedArgument(node *FunctionCallNode, context map[string]Value, index int) (*EvaluationResult, error) {
	if index < 0 || index >= len(node.Arguments) {
		return nil, fmt.Errorf("argument index %d out of range", index)
	}
	return node.Arguments[index].Evaluate(context)
}

func decimalArgument(node *FunctionCallNode, context map[string]Value, index int, name string) (Decimal, error) {
	result, err := evaluatedArgument(node, context, index)
	if err != nil {
		return Decimal{}, err
	}
	decimal, err := decimalFromAny(result.Value)
	if err != nil {
		return Decimal{}, fmt.Errorf("%s must be numeric: %w", name, err)
	}
	return decimal, nil
}

func floatArgument(node *FunctionCallNode, context map[string]Value, index int, name string) (float64, error) {
	decimal, err := decimalArgument(node, context, index, name)
	if err != nil {
		return 0, err
	}
	return decimalFloat64(decimal), nil
}

func integerFunctionArgument(node *FunctionCallNode, context map[string]Value, index int, name string) (int64, error) {
	result, err := evaluatedArgument(node, context, index)
	if err != nil {
		return 0, err
	}
	if result.Type != ValueTypeInteger {
		return 0, diagnosticError(CodeTypeMismatch, fmt.Sprintf("%s must be an integer", name))
	}
	return toInt(result.Value)
}

func stringFunctionArgument(node *FunctionCallNode, context map[string]Value, index int, name string) (string, error) {
	result, err := evaluatedArgument(node, context, index)
	if err != nil {
		return "", err
	}
	value, ok := result.Value.(string)
	if result.Type != ValueTypeString || !ok {
		return "", diagnosticError(CodeTypeMismatch, fmt.Sprintf("%s must be a string", name))
	}
	return value, nil
}

func boolFunctionArgument(node *FunctionCallNode, context map[string]Value, index int, name string) (bool, error) {
	result, err := evaluatedArgument(node, context, index)
	if err != nil {
		return false, err
	}
	value, err := toBool(result)
	if err != nil {
		return false, fmt.Errorf("%s must be boolean-compatible: %w", name, err)
	}
	return value, nil
}

func decimalFloat64(decimal Decimal) float64 {
	value, _ := decimal.rat().Float64()
	return value
}

func decimalResultFromFloat(value float64) (*EvaluationResult, error) {
	decimal, err := decimalFromFloat(value)
	if err != nil {
		return nil, err
	}
	return newEvaluationResult(ValueTypeDecimal, decimal), nil
}

func decimalResult(value Decimal) *EvaluationResult {
	return newEvaluationResult(ValueTypeDecimal, value)
}

func moneyOrDecimalResult(source *EvaluationResult, amount Decimal) (*EvaluationResult, error) {
	if source.Type != ValueTypeMoney {
		return decimalResult(amount), nil
	}
	money, ok := source.Value.(Money)
	if !ok {
		return nil, fmt.Errorf(errTypeAssertionMoney)
	}
	money.Amount = amount
	return newEvaluationResult(ValueTypeMoney, money), nil
}
