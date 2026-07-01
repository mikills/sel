package sel

import "fmt"

type prefixEvaluator func(value *EvaluationResult, pos int) (*EvaluationResult, error)
type functionEvaluator func(node *FunctionCallNode, context map[string]Value) (*EvaluationResult, error)

var prefixEvaluators = map[TokenType]prefixEvaluator{
	TokenMinus: evalUnaryMinus,
	TokenNot:   evalUnaryNot,
}

var functionEvaluators = map[string]functionEvaluator{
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

	FunctionPMT:                  evaluatePMTFunction,
	FunctionRemainingBalance:     evaluateRemainingBalanceFunction,
	FunctionInterestPayment:      evaluateInterestPaymentFunction,
	FunctionPrincipalPayment:     evaluatePrincipalPaymentFunction,
	FunctionAmortizationSchedule: evaluateAmortizationScheduleFunction,
	FunctionAPR:                  evaluateAPRFunction,
	FunctionNPV:                  evaluateNPVFunction,
	FunctionIRR:                  evaluateIRRFunction,
	FunctionEffectiveAnnualRate:  evaluateEffectiveAnnualRateFunction,

	FunctionDTI:          evaluateDTIFunction,
	FunctionLTV:          evaluateLTVFunction,
	FunctionUtilization:  evaluateUtilizationFunction,
	FunctionExpectedLoss: evaluateExpectedLossFunction,
	FunctionRiskGrade:    evaluateRiskGradeFunction,

	FunctionSigmoid:                evaluateSigmoidFunction,
	FunctionLogit:                  evaluateLogitFunction,
	FunctionOdds:                   evaluateOddsFunction,
	FunctionProbabilityFromOdds:    evaluateProbabilityFromOddsFunction,
	FunctionBayesUpdate:            evaluateBayesUpdateFunction,
	FunctionBetaMean:               evaluateBetaMeanFunction,
	FunctionBetaPosteriorAlpha:     evaluateBetaPosteriorAlphaFunction,
	FunctionBetaPosteriorBeta:      evaluateBetaPosteriorBetaFunction,
	FunctionBetaBinomialPredictive: evaluateBetaBinomialPredictiveFunction,
	FunctionNormalCDF:              evaluateNormalCDFFunction,
	FunctionZScore:                 evaluateZScoreFunction,
	FunctionLog:                    evaluateLogFunction,
	FunctionExp:                    evaluateExpFunction,
	FunctionPow:                    evaluatePowFunction,

	FunctionMap:         evaluateMapFunction,
	FunctionReduce:      evaluateReduceFunction,
	FunctionCount:       evaluateCountFunction,
	FunctionAny:         evaluateAnyFunction,
	FunctionAll:         evaluateAllFunction,
	FunctionWeightedSum: evaluateWeightedSumFunction,
	FunctionDot:         evaluateDotFunction,

	FunctionPercent: evaluatePercentFunction,
	FunctionBPS:     evaluateBPSFunction,
	FunctionRate:    evaluateRateFunction,

	FunctionMonthsBetween: evaluateMonthsBetweenFunction,
	FunctionAddMonths:     evaluateAddMonthsFunction,
	FunctionDayCount:      evaluateDayCountFunction,

	FunctionDecision: evaluateDecisionFunction,
	FunctionReason:   evaluateReasonFunction,
	FunctionFailIf:   evaluateFailIfFunction,
	FunctionGrade:    evaluateGradeFunction,
}

func isLogicalOperator(token TokenType) bool {
	return token == TokenAnd || token == TokenOr
}

func evaluateLazyLogicalOp(
	left *EvaluationResult,
	right ExpressionNode,
	context map[string]Value,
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

func evaluateRightLogicalBool(right ExpressionNode, context map[string]Value, op TokenType, pos int) (bool, error) {
	rightResult, err := right.Evaluate(context)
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

func evaluateBinaryOperator(op TokenType, left, right *EvaluationResult, pos int) (*EvaluationResult, error) {
	if result, ok, err := evaluateArithmeticOperator(op, left, right); ok || err != nil {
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

func evaluateArithmeticOperator(op TokenType, left, right *EvaluationResult) (*EvaluationResult, bool, error) {
	var result *EvaluationResult
	var err error
	matched := true
	switch op {
	case TokenPlus:
		result, err = evaluatePlusOp(left, right)
	case TokenMinus:
		result, err = evaluateMinusOp(left, right)
	case TokenMultiply:
		result, err = evaluateMultiplyOp(left, right)
	case TokenDivide:
		result, err = evaluateDivideOp(left, right)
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
		return &EvaluationResult{Type: ValueTypeInteger, Value: -intVal}, nil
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
