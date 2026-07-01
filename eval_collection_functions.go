package sel

import "maps"

const collectionContextExtraBindings = argCountThree

func evaluateMapFunction(node *FunctionCallNode, context map[string]Value) (*EvaluationResult, error) {
	if err := requireArgumentCount(node, FunctionMap, 2); err != nil {
		return nil, err
	}
	items, err := evaluatedArrayArgument(node, context, 0, "map function requires array argument")
	if err != nil {
		return nil, err
	}
	result := make([]any, 0, len(items))
	itemContext := collectionItemContext(context)
	for index, item := range items {
		setCollectionItemContext(itemContext, context, item, index)
		value, err := node.Arguments[1].Evaluate(itemContext)
		if err != nil {
			return nil, err
		}
		result = append(result, value.Value)
	}
	return newEvaluationResult(ValueTypeArray, result), nil
}

func evaluateReduceFunction(node *FunctionCallNode, context map[string]Value) (*EvaluationResult, error) {
	if err := requireArgumentCount(node, FunctionReduce, argCountThree); err != nil {
		return nil, err
	}
	items, err := evaluatedArrayArgument(node, context, 0, "reduce function requires array argument")
	if err != nil {
		return nil, err
	}
	accumulator, err := evaluatedArgument(node, context, 1)
	if err != nil {
		return nil, err
	}
	itemContext := collectionItemContext(context)
	for index, item := range items {
		setCollectionItemContext(itemContext, context, item, index)
		itemContext["acc"] = Value{Type: accumulator.Type, Value: accumulator.Value}
		accumulator, err = node.Arguments[2].Evaluate(itemContext)
		if err != nil {
			return nil, err
		}
	}
	return accumulator, nil
}

func evaluateCountFunction(node *FunctionCallNode, context map[string]Value) (*EvaluationResult, error) {
	if err := requireArgumentCount(node, FunctionCount, 2); err != nil {
		return nil, err
	}
	items, err := evaluatedArrayArgument(node, context, 0, "count function requires array argument")
	if err != nil {
		return nil, err
	}
	count := int64(0)
	itemContext := collectionItemContext(context)
	for index, item := range items {
		setCollectionItemContext(itemContext, context, item, index)
		keep, err := evaluateFilterPredicate(node.Arguments[1], itemContext)
		if err != nil {
			return nil, err
		}
		if keep {
			count++
		}
	}
	return newEvaluationResult(ValueTypeInteger, count), nil
}

func evaluateAnyFunction(node *FunctionCallNode, context map[string]Value) (*EvaluationResult, error) {
	return evaluateQuantifierFunction(node, context, true)
}

func evaluateAllFunction(node *FunctionCallNode, context map[string]Value) (*EvaluationResult, error) {
	return evaluateQuantifierFunction(node, context, false)
}

func evaluateQuantifierFunction(node *FunctionCallNode, context map[string]Value, anyMode bool) (*EvaluationResult, error) {
	functionName := FunctionAll
	if anyMode {
		functionName = FunctionAny
	}
	if err := requireArgumentCount(node, functionName, 2); err != nil {
		return nil, err
	}
	items, err := evaluatedArrayArgument(node, context, 0, functionName+" function requires array argument")
	if err != nil {
		return nil, err
	}
	itemContext := collectionItemContext(context)
	for index, item := range items {
		setCollectionItemContext(itemContext, context, item, index)
		keep, err := evaluateFilterPredicate(node.Arguments[1], itemContext)
		if err != nil {
			return nil, err
		}
		if anyMode && keep {
			return newEvaluationResult(ValueTypeBool, true), nil
		}
		if !anyMode && !keep {
			return newEvaluationResult(ValueTypeBool, false), nil
		}
	}
	return newEvaluationResult(ValueTypeBool, !anyMode), nil
}

func evaluateWeightedSumFunction(node *FunctionCallNode, context map[string]Value) (*EvaluationResult, error) {
	return evaluateDotProductLike(node, context, FunctionWeightedSum)
}

func evaluateDotFunction(node *FunctionCallNode, context map[string]Value) (*EvaluationResult, error) {
	return evaluateDotProductLike(node, context, FunctionDot)
}

func evaluateDotProductLike(node *FunctionCallNode, context map[string]Value, functionName string) (*EvaluationResult, error) {
	if err := requireArgumentCount(node, functionName, 2); err != nil {
		return nil, err
	}
	left, right, err := pairedNumericArrays(node, context, functionName)
	if err != nil {
		return nil, err
	}
	total := decimalFromInt(0)
	for index := range left {
		leftValue, err := decimalFromAny(left[index])
		if err != nil {
			return nil, err
		}
		rightValue, err := decimalFromAny(right[index])
		if err != nil {
			return nil, err
		}
		total = total.Add(leftValue.Mul(rightValue))
	}
	return decimalResult(total), nil
}

func pairedNumericArrays(node *FunctionCallNode, context map[string]Value, functionName string) ([]any, []any, error) {
	left, err := evaluatedArrayArgument(node, context, 0, functionName+" function requires first array")
	if err != nil {
		return nil, nil, err
	}
	right, err := evaluatedArrayArgument(node, context, 1, functionName+" function requires second array")
	if err != nil {
		return nil, nil, err
	}
	if len(left) != len(right) {
		return nil, nil, errMismatchedArrayLengths(functionName)
	}
	return left, right, nil
}

func errMismatchedArrayLengths(functionName string) error {
	return &ExpressionError{Type: ErrSyntaxError, Message: functionName + " arrays must have the same length"}
}

func collectionItemContext(context map[string]Value) map[string]Value {
	return make(map[string]Value, len(context)+collectionContextExtraBindings)
}

func setCollectionItemContext(itemContext, context map[string]Value, item any, index int) {
	clear(itemContext)
	maps.Copy(itemContext, context)
	itemContext["item"] = Value{Type: getValueType(item), Value: item}
	itemContext["index"] = Value{Type: ValueTypeInteger, Value: int64(index)}
}
