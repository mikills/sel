package sel

import "fmt"

func evaluateDecimalFunction(node *FunctionCallNode, context map[string]Value) (*EvaluationResult, error) {
	if len(node.Arguments) != 1 {
		return nil, fmt.Errorf("decimal function requires exactly 1 argument")
	}
	result, err := node.Arguments[0].Evaluate(context)
	if err != nil {
		return nil, err
	}
	decimal, err := decimalFromAny(result.Value)
	if err != nil {
		return nil, err
	}
	return newEvaluationResult(ValueTypeDecimal, decimal), nil
}

func evaluateMoneyFunction(node *FunctionCallNode, context map[string]Value) (*EvaluationResult, error) {
	if len(node.Arguments) != 2 {
		return nil, fmt.Errorf("money function requires exactly 2 arguments (amount, currency)")
	}
	amountResult, err := node.Arguments[0].Evaluate(context)
	if err != nil {
		return nil, err
	}
	currencyResult, err := node.Arguments[1].Evaluate(context)
	if err != nil {
		return nil, err
	}
	if currencyResult.Type != ValueTypeString {
		return nil, fmt.Errorf("money currency must be a string")
	}

	amount, err := decimalFromAny(amountResult.Value)
	if err != nil {
		return nil, err
	}
	money, err := NewMoney(amount, currencyResult.Value.(string))
	if err != nil {
		return nil, err
	}
	return newEvaluationResult(ValueTypeMoney, money), nil
}

func evaluateAmountFunction(node *FunctionCallNode, context map[string]Value) (*EvaluationResult, error) {
	money, err := singleMoneyArgument(node, context, FunctionAmount)
	if err != nil {
		return nil, err
	}
	return newEvaluationResult(ValueTypeDecimal, money.Amount), nil
}

func evaluateCurrencyFunction(node *FunctionCallNode, context map[string]Value) (*EvaluationResult, error) {
	money, err := singleMoneyArgument(node, context, FunctionCurrency)
	if err != nil {
		return nil, err
	}
	return newEvaluationResult(ValueTypeString, money.Currency), nil
}

func evaluateRoundFunction(node *FunctionCallNode, context map[string]Value) (*EvaluationResult, error) {
	return evaluateRoundingFunction(node, context, FunctionRound, RoundHalfAwayFromZero)
}

func evaluateFloorFunction(node *FunctionCallNode, context map[string]Value) (*EvaluationResult, error) {
	return evaluateRoundingFunction(node, context, FunctionFloor, RoundFloor)
}

func evaluateCeilFunction(node *FunctionCallNode, context map[string]Value) (*EvaluationResult, error) {
	return evaluateRoundingFunction(node, context, FunctionCeil, RoundCeil)
}

func evaluateBankersRoundFunction(node *FunctionCallNode, context map[string]Value) (*EvaluationResult, error) {
	return evaluateRoundingFunction(node, context, FunctionBankers, RoundHalfEven)
}

func evaluateRoundUpFunction(node *FunctionCallNode, context map[string]Value) (*EvaluationResult, error) {
	return evaluateRoundingFunction(node, context, FunctionRoundUp, RoundAwayFromZero)
}

func evaluateRoundDownFunction(node *FunctionCallNode, context map[string]Value) (*EvaluationResult, error) {
	return evaluateRoundingFunction(node, context, FunctionRoundDown, RoundTowardZero)
}

func evaluateRoundingFunction(
	node *FunctionCallNode,
	context map[string]Value,
	functionName string,
	mode RoundingMode,
) (*EvaluationResult, error) {
	if len(node.Arguments) != 2 {
		return nil, fmt.Errorf("%s function requires exactly 2 arguments (value, places)", functionName)
	}
	valueResult, err := node.Arguments[0].Evaluate(context)
	if err != nil {
		return nil, err
	}
	places, err := integerArgument(node.Arguments[1], context)
	if err != nil {
		return nil, err
	}
	return roundEvaluationResult(valueResult, int(places), mode)
}

func roundEvaluationResult(result *EvaluationResult, places int, mode RoundingMode) (*EvaluationResult, error) {
	if result.Type == ValueTypeMoney {
		money, ok := result.Value.(Money)
		if !ok {
			return nil, fmt.Errorf(errTypeAssertionMoney)
		}
		money.Amount = money.Amount.Round(places, mode)
		return newEvaluationResult(ValueTypeMoney, money), nil
	}
	decimal, err := decimalFromAny(result.Value)
	if err != nil {
		return nil, err
	}
	return newEvaluationResult(ValueTypeDecimal, decimal.Round(places, mode)), nil
}

func integerArgument(argument ExpressionNode, context map[string]Value) (int64, error) {
	result, err := argument.Evaluate(context)
	if err != nil {
		return 0, err
	}
	if result.Type != ValueTypeInteger {
		return 0, fmt.Errorf("places argument must be an integer")
	}
	return toInt(result.Value)
}

func singleMoneyArgument(node *FunctionCallNode, context map[string]Value, functionName string) (Money, error) {
	if len(node.Arguments) != 1 {
		return Money{}, fmt.Errorf("%s function requires exactly 1 money argument", functionName)
	}
	result, err := node.Arguments[0].Evaluate(context)
	if err != nil {
		return Money{}, err
	}
	money, ok := result.Value.(Money)
	if result.Type != ValueTypeMoney || !ok {
		return Money{}, fmt.Errorf("%s function requires a money argument, got %s", functionName, result.Type)
	}
	return money, nil
}
