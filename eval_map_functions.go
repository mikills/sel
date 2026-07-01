package sel

import "fmt"

func evaluateGetFunction(node *FunctionCallNode, context map[string]Value) (*EvaluationResult, error) {
	if len(node.Arguments) != argCountThree {
		return nil, fmt.Errorf("get function requires exactly 3 arguments (map, key, and default value)")
	}

	mapValue, err := evaluatedMapArgument(node.Arguments[0], context)
	if err != nil {
		return nil, err
	}
	keyValue, err := evaluatedStringArgument(node.Arguments[1], context)
	if err != nil {
		return nil, err
	}

	value, exists := mapValue[keyValue]
	if exists {
		return newEvaluationResult(getValueType(value), value), nil
	}
	return node.Arguments[2].Evaluate(context)
}

func evaluatedMapArgument(argument ExpressionNode, context map[string]Value) (map[string]any, error) {
	result, err := argument.Evaluate(context)
	if err != nil {
		return nil, err
	}
	if result.Type != ValueTypeMap {
		return nil, fmt.Errorf("first argument to get must be a map, got %s", result.Type)
	}

	mapValue, ok := result.Value.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("first argument to get is not a valid map")
	}
	return mapValue, nil
}

func evaluatedStringArgument(argument ExpressionNode, context map[string]Value) (string, error) {
	result, err := argument.Evaluate(context)
	if err != nil {
		return "", err
	}
	if result.Type != ValueTypeString {
		return "", fmt.Errorf("second argument to get must be a string key, got %s", result.Type)
	}

	value, ok := result.Value.(string)
	if !ok {
		return "", fmt.Errorf("second argument to get is not a valid string")
	}
	return value, nil
}
