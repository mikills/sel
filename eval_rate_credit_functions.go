package sel

import (
	"fmt"

	seleval "github.com/mikills/sel/eval"
)

func evaluatePercentFunction(node *FunctionCallNode, context map[string]Value) (*EvaluationResult, error) {
	if err := requireArgumentCount(node, FunctionPercent, 1); err != nil {
		return nil, err
	}
	value, err := decimalArgument(node, context, 0, "percent value")
	if err != nil {
		return nil, err
	}
	result, err := value.Div(decimalFromInt(100))
	if err != nil {
		return nil, err
	}
	return decimalResult(result), nil
}

func evaluateBPSFunction(node *FunctionCallNode, context map[string]Value) (*EvaluationResult, error) {
	if err := requireArgumentCount(node, FunctionBPS, 1); err != nil {
		return nil, err
	}
	value, err := decimalArgument(node, context, 0, "basis points")
	if err != nil {
		return nil, err
	}
	result, err := value.Div(decimalFromInt(10_000))
	if err != nil {
		return nil, err
	}
	return decimalResult(result), nil
}

func evaluateRateFunction(node *FunctionCallNode, context map[string]Value) (*EvaluationResult, error) {
	if err := requireArgumentRange(node, FunctionRate, 1, 2); err != nil {
		return nil, err
	}
	value, err := decimalArgument(node, context, 0, "rate value")
	if err != nil {
		return nil, err
	}
	if len(node.Arguments) == 1 {
		return decimalResult(value), nil
	}
	unit, err := stringFunctionArgument(node, context, 1, "rate unit")
	if err != nil {
		return nil, err
	}
	return rateByUnit(value, unit)
}

func rateByUnit(value Decimal, unit string) (*EvaluationResult, error) {
	switch unit {
	case "decimal", "ratio":
		return decimalResult(value), nil
	case "percent", "%":
		result, err := value.Div(decimalFromInt(100))
		if err != nil {
			return nil, err
		}
		return decimalResult(result), nil
	case "bps", "basisPoints":
		result, err := value.Div(decimalFromInt(10_000))
		if err != nil {
			return nil, err
		}
		return decimalResult(result), nil
	default:
		return nil, fmt.Errorf("unsupported rate unit %q", unit)
	}
}

func evaluateDTIFunction(node *FunctionCallNode, context map[string]Value) (*EvaluationResult, error) {
	return evaluateRatioFunction(node, context, FunctionDTI, "monthly debt", "monthly income")
}

func evaluateLTVFunction(node *FunctionCallNode, context map[string]Value) (*EvaluationResult, error) {
	return evaluateRatioFunction(node, context, FunctionLTV, "loan amount", "collateral value")
}

func evaluateUtilizationFunction(node *FunctionCallNode, context map[string]Value) (*EvaluationResult, error) {
	return evaluateRatioFunction(node, context, FunctionUtilization, "balance", "credit limit")
}

func evaluateRatioFunction(
	node *FunctionCallNode,
	context map[string]Value,
	functionName, numeratorName, denominatorName string,
) (*EvaluationResult, error) {
	if err := requireArgumentCount(node, functionName, 2); err != nil {
		return nil, err
	}
	numerator, err := decimalArgument(node, context, 0, numeratorName)
	if err != nil {
		return nil, err
	}
	denominator, err := decimalArgument(node, context, 1, denominatorName)
	if err != nil {
		return nil, err
	}
	value, err := numerator.Div(denominator)
	if err != nil {
		return nil, err
	}
	return decimalResult(value), nil
}

func evaluateExpectedLossFunction(node *FunctionCallNode, context map[string]Value) (*EvaluationResult, error) {
	if err := requireArgumentCount(node, FunctionExpectedLoss, argCountThree); err != nil {
		return nil, err
	}
	pd, err := decimalArgument(node, context, 0, "probability of default")
	if err != nil {
		return nil, err
	}
	lgd, err := decimalArgument(node, context, 1, "loss given default")
	if err != nil {
		return nil, err
	}
	eadResult, err := evaluatedArgument(node, context, 2)
	if err != nil {
		return nil, err
	}
	ead, err := exposureDecimal(eadResult)
	if err != nil {
		return nil, err
	}
	loss := pd.Mul(lgd).Mul(ead)
	return moneyOrDecimalResult(eadResult, loss)
}

func evaluateRiskGradeFunction(node *FunctionCallNode, context map[string]Value) (*EvaluationResult, error) {
	if err := requireArgumentCount(node, FunctionRiskGrade, 1); err != nil {
		return nil, err
	}
	score, err := integerFunctionArgument(node, context, 0, "score")
	if err != nil {
		return nil, err
	}
	return newEvaluationResult(ValueTypeString, seleval.RiskGrade(score)), nil
}

func exposureDecimal(result *EvaluationResult) (Decimal, error) {
	if result.Type == ValueTypeMoney {
		money, ok := result.Value.(Money)
		if !ok {
			return Decimal{}, fmt.Errorf(errTypeAssertionMoney)
		}
		return money.Amount, nil
	}
	decimal, err := decimalFromAny(result.Value)
	if err != nil {
		return Decimal{}, fmt.Errorf("exposure at default must be numeric: %w", err)
	}
	return decimal, nil
}
