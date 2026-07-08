package sel

import "fmt"

func evaluateDecimalFunction(node *FunctionCallNode, context *evalState) (*EvaluationResult, error) {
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
	decimalResult := newEvaluationResult(ValueTypeDecimal, decimal)
	return decimalResult, enforceResultDecimalBits(context, decimalResult)
}

func evaluateMoneyFunction(node *FunctionCallNode, context *evalState) (*EvaluationResult, error) {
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
	moneyResult := newEvaluationResult(ValueTypeMoney, money)
	return moneyResult, enforceResultDecimalBits(context, moneyResult)
}

func evaluateAmountFunction(node *FunctionCallNode, context *evalState) (*EvaluationResult, error) {
	money, err := singleMoneyArgument(node, context, FunctionAmount)
	if err != nil {
		return nil, err
	}
	return newEvaluationResult(ValueTypeDecimal, money.Amount), nil
}

func evaluateCurrencyFunction(node *FunctionCallNode, context *evalState) (*EvaluationResult, error) {
	money, err := singleMoneyArgument(node, context, FunctionCurrency)
	if err != nil {
		return nil, err
	}
	return newEvaluationResult(ValueTypeString, money.Currency), nil
}

func evaluateRoundFunction(node *FunctionCallNode, context *evalState) (*EvaluationResult, error) {
	return evaluateRoundingFunction(node, context, FunctionRound, RoundHalfAwayFromZero)
}

func evaluateFloorFunction(node *FunctionCallNode, context *evalState) (*EvaluationResult, error) {
	return evaluateRoundingFunction(node, context, FunctionFloor, RoundFloor)
}

func evaluateCeilFunction(node *FunctionCallNode, context *evalState) (*EvaluationResult, error) {
	return evaluateRoundingFunction(node, context, FunctionCeil, RoundCeil)
}

func evaluateBankersRoundFunction(node *FunctionCallNode, context *evalState) (*EvaluationResult, error) {
	return evaluateRoundingFunction(node, context, FunctionBankers, RoundHalfEven)
}

func evaluateRoundUpFunction(node *FunctionCallNode, context *evalState) (*EvaluationResult, error) {
	return evaluateRoundingFunction(node, context, FunctionRoundUp, RoundAwayFromZero)
}

func evaluateRoundDownFunction(node *FunctionCallNode, context *evalState) (*EvaluationResult, error) {
	return evaluateRoundingFunction(node, context, FunctionRoundDown, RoundTowardZero)
}

// maxRoundingPlaces bounds the 10^places rational built during rounding; far
// beyond any legitimate precision, far below memory-exhaustion territory.
const maxRoundingPlaces = 10_000

func evaluateRoundingFunction(
	node *FunctionCallNode,
	context *evalState,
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
	// Rounding to p places builds a 10^p rational; unbounded p is a memory bomb.
	if places > maxRoundingPlaces {
		return nil, diagnosticError(
			CodeInvalidArgument,
			fmt.Sprintf("%s places must be at most %d", functionName, maxRoundingPlaces),
		)
	}
	rounded, err := roundEvaluationResult(valueResult, int(places), mode)
	if err != nil {
		return nil, err
	}
	return rounded, enforceResultDecimalBits(context, rounded)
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

func integerArgument(argument ExpressionNode, context *evalState) (int64, error) {
	result, err := argument.Evaluate(context)
	if err != nil {
		return 0, err
	}
	if result.Type != ValueTypeInteger {
		return 0, fmt.Errorf("places argument must be an integer")
	}
	return toInt(result.Value)
}

func singleMoneyArgument(node *FunctionCallNode, context *evalState, functionName string) (Money, error) {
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
