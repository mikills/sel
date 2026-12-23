package sel

import (
	"fmt"
	"math"
)

type prefixEvaluator func(value *EvaluationResult, pos int) (*EvaluationResult, error)
type functionEvaluator func(node *FunctionCallNode, context *evalState) (*EvaluationResult, error)

var prefixEvaluators = map[TokenType]prefixEvaluator{
	TokenMinus: evalUnaryMinus,
	TokenNot:   evalUnaryNot,
}

// coreFunctionEvaluators holds the language-level builtins. Domain functions
// (finance, credit, probability, policy, date conventions) are provided by the
// finance plugin package through WithFunctionSpecs and are never registered here.
var coreFunctionEvaluators = map[string]functionEvaluator{
	FunctionFilter:    evaluateFilterFunction,
	FunctionLen:       evaluateLenFunction,
	FunctionSum:       evaluateSumFunction,
	FunctionSort:      evaluateSortFunction,
	FunctionDate:      evaluateDateFunction,
	FunctionDateDiff:  evaluateDateDiffFunction,
	FunctionYear:      evaluateDateYearFunction,
	FunctionMonth:     evaluateDateMonthFunction,
	FunctionDay:       evaluateDateDayFunction,
	FunctionMin:       evaluateMinFunction,
	FunctionMax:       evaluateMaxFunction,
	FunctionAvg:       evaluateAvgFunction,
	FunctionGet:       evaluateGetFunction,
	FunctionDecimal:   evaluateDecimalFunction,
	FunctionMoney:     evaluateMoneyFunction,
	FunctionAmount:    evaluateAmountFunction,
	FunctionCurrency:  evaluateCurrencyFunction,
	FunctionRound:     evaluateRoundFunction,
	FunctionFloor:     evaluateFloorFunction,
	FunctionCeil:      evaluateCeilFunction,
	FunctionBankers:   evaluateBankersRoundFunction,
	FunctionRoundUp:   evaluateRoundUpFunction,
	FunctionRoundDown: evaluateRoundDownFunction,

	FunctionIntDiv: evaluateIntDivFunction,

	FunctionMap:         evaluateMapFunction,
	FunctionReduce:      evaluateReduceFunction,
	FunctionCount:       evaluateCountFunction,
	FunctionAny:         evaluateAnyFunction,
	FunctionAll:         evaluateAllFunction,
	FunctionWeightedSum: evaluateWeightedSumFunction,
	FunctionDot:         evaluateDotFunction,
}

func isLogicalOperator(token TokenType) bool {
	return token == TokenAnd || token == TokenOr
}

func evaluateLazyLogicalOp(
	left *EvaluationResult,
	right ExpressionNode,
	context *evalState,
	op TokenType,
	pos int,
) (*EvaluationResult, error) {
	leftBool, err := logicalBool(left, op, pos)
	if err != nil {
		return nil, err
	}
	if value, ok := shortCircuitValue(leftBool, op); ok {
		return newEvaluationResult(ValueTypeBool, value), nil
	}

	rightBool, err := evaluateRightLogicalBool(right, context, op, pos)
	if err != nil {
		return nil, err
	}
	return newEvaluationResult(ValueTypeBool, combineLogicalValues(leftBool, rightBool, op)), nil
}

func logicalBool(result *EvaluationResult, op TokenType, pos int) (bool, error) {
	value, err := toBool(result)
	if err != nil {
		return false, fmt.Errorf("%s operator error: %v at position %d", getOperatorSymbol(op), err, pos)
	}
	return value, nil
}

func shortCircuitValue(leftBool bool, op TokenType) (bool, bool) {
	if op == TokenOr && leftBool {
		return true, true
	}
	if op == TokenAnd && !leftBool {
		return false, true
	}
	return false, false
}

func evaluateRightLogicalBool(right ExpressionNode, context *evalState, op TokenType, pos int) (bool, error) {
	rightResult, err := context.evaluate(right)
	if err != nil {
		return false, err
	}
	return logicalBool(rightResult, op, pos)
}

func combineLogicalValues(left, right bool, op TokenType) bool {
	if op == TokenOr {
		return left || right
	}
	return left && right
}

func evaluateBinaryOperator(
	state *evalState,
	op TokenType,
	left, right *EvaluationResult,
	pos int,
) (*EvaluationResult, error) {
	if result, ok, err := evaluateArithmeticOperator(state, op, left, right); ok || err != nil {
		return result, err
	}
	if result, ok, err := evaluateEqualityOperator(op, left, right); ok || err != nil {
		return result, err
	}
	if result, ok, err := evaluateRelationalOperator(op, left, right, pos); ok || err != nil {
		return result, err
	}
	return nil, fmt.Errorf("unsupported operator %s", op)
}

func evaluateArithmeticOperator(
	state *evalState,
	op TokenType,
	left, right *EvaluationResult,
) (*EvaluationResult, bool, error) {
	var result *EvaluationResult
	var err error
	matched := true
	switch op {
	case TokenPlus:
		result, err = evaluatePlusOp(state, left, right)
	case TokenMinus:
		result, err = evaluateMinusOp(state, left, right)
	case TokenMultiply:
		result, err = evaluateMultiplyOp(state, left, right)
	case TokenDivide:
		result, err = evaluateDivideOp(state, left, right)
	case TokenModulo:
		result, err = evaluateModuloOp(left, right)
	default:
		matched = false
	}
	return result, matched, err
}

func evaluateEqualityOperator(op TokenType, left, right *EvaluationResult) (*EvaluationResult, bool, error) {
	var result *EvaluationResult
	var err error
	matched := true
	switch op {
	case TokenEqual:
		result, err = evaluateIsEqualOp(left, right)
	case TokenNotEqual:
		result, err = evaluateIsNotEqualOp(left, right)
	default:
		matched = false
	}
	return result, matched, err
}

func evaluateRelationalOperator(op TokenType, left, right *EvaluationResult, pos int) (*EvaluationResult, bool, error) {
	var symbol string
	matched := true
	switch op {
	case TokenLessThan:
		symbol = "<"
	case TokenLessThanOrEqual:
		symbol = "<="
	case TokenGreaterThan:
		symbol = ">"
	case TokenGreaterThanOrEqual:
		symbol = ">="
	default:
		matched = false
	}
	if !matched {
		return nil, false, nil
	}
	result, err := evaluateRelationalOp(left, right, symbol, pos)
	return result, true, err
}

func evalUnaryMinus(value *EvaluationResult, pos int) (*EvaluationResult, error) {
	switch value.Type {
	case ValueTypeInteger:
		intVal, err := toInt(value.Value)
		if err != nil {
			return nil, fmt.Errorf("type assertion failed for integer at position %d", pos)
		}
		if intVal == math.MinInt64 {
			return nil, integerOverflowError("negation")
		}
		return &EvaluationResult{Type: ValueTypeInteger, Value: -intVal}, nil
	case ValueTypeDecimal:
		d, ok := decimalValue(value.Value)
		if !ok {
			return nil, fmt.Errorf("type assertion failed for decimal at position %d", pos)
		}
		return decimalResult(Decimal{}.Sub(d)), nil
	case ValueTypeFloat:
		floatVal, err := toFloat(value.Value)
		if err != nil {
			return nil, fmt.Errorf("type assertion failed for float at position %d", pos)
		}
		return &EvaluationResult{Type: ValueTypeFloat, Value: -floatVal}, nil
	default:
		return nil, fmt.Errorf("cannot apply unary minus to non-numeric type at position %d", pos)
	}
}

func evalUnaryNot(value *EvaluationResult, pos int) (*EvaluationResult, error) {
	boolVal, err := toBool(value)
	if err != nil {
		return nil, fmt.Errorf("cannot apply NOT operator: %v at position %d", err, pos)
	}
	return &EvaluationResult{Type: ValueTypeBool, Value: !boolVal}, nil
}
