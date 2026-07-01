package sel

import (
	"errors"
	"fmt"
	"math"
	"time"
)

const floatEqualityTolerance = 1e-9

type numericResult struct {
	isFloat  bool
	intVal   int64
	floatVal float64
}

type integerBinaryOp func(left, right int64) (int64, error)
type floatBinaryOp func(left, right float64) (float64, error)

func evaluatePlusOp(left, right *EvaluationResult) (*EvaluationResult, error) {
	if left.Type == ValueTypeString || right.Type == ValueTypeString {
		return evaluateStringConcat(left, right)
	}
	if result, ok, err := evaluateFastNumericBinary(left, right, addInts, addFloats); ok || err != nil {
		return result, err
	}
	if result, ok, err := evaluateDecimalOrMoneyBinary(left, right, TokenPlus); ok || err != nil {
		return result, err
	}
	return evaluateNumericBinary(left, right, "addition", addInts, addFloats)
}

func evaluateMinusOp(left, right *EvaluationResult) (*EvaluationResult, error) {
	if result, ok, err := evaluateFastNumericBinary(left, right, subtractInts, subtractFloats); ok || err != nil {
		return result, err
	}
	if result, ok, err := evaluateDecimalOrMoneyBinary(left, right, TokenMinus); ok || err != nil {
		return result, err
	}
	return evaluateNumericBinary(left, right, "subtraction", subtractInts, subtractFloats)
}

func evaluateMultiplyOp(left, right *EvaluationResult) (*EvaluationResult, error) {
	if result, ok, err := evaluateFastNumericBinary(left, right, multiplyInts, multiplyFloats); ok || err != nil {
		return result, err
	}
	if result, ok, err := evaluateDecimalOrMoneyBinary(left, right, TokenMultiply); ok || err != nil {
		return result, err
	}
	return evaluateNumericBinary(left, right, "multiplication", multiplyInts, multiplyFloats)
}

func evaluateDivideOp(left, right *EvaluationResult) (*EvaluationResult, error) {
	if result, ok, err := evaluateFastNumericBinary(left, right, divideInts, divideFloats); ok || err != nil {
		return result, err
	}
	if result, ok, err := evaluateDecimalOrMoneyBinary(left, right, TokenDivide); ok || err != nil {
		return result, err
	}
	return evaluateNumericBinary(left, right, "division", divideInts, divideFloats)
}

func evaluateModuloOp(left, right *EvaluationResult) (*EvaluationResult, error) {
	if left.Type != ValueTypeInteger || right.Type != ValueTypeInteger {
		return nil, fmt.Errorf("cannot perform modulo %s and %s", left.Type, right.Type)
	}

	leftInt, err := toInt(left.Value)
	if err != nil {
		return nil, err
	}
	rightInt, err := toInt(right.Value)
	if err != nil {
		return nil, err
	}
	if rightInt == 0 {
		return nil, errors.New("modulo by zero")
	}

	return newEvaluationResult(ValueTypeInteger, leftInt%rightInt), nil
}

func evaluateStringConcat(left, right *EvaluationResult) (*EvaluationResult, error) {
	if left.Type != ValueTypeString || right.Type != ValueTypeString {
		return nil, fmt.Errorf("cannot perform addition %s and %s", left.Type, right.Type)
	}
	return newEvaluationResult(ValueTypeString, left.Value.(string)+right.Value.(string)), nil
}

func evaluateFastNumericBinary(
	left, right *EvaluationResult,
	intOp integerBinaryOp,
	floatOp floatBinaryOp,
) (*EvaluationResult, bool, error) {
	if left.Type == ValueTypeInteger && right.Type == ValueTypeInteger {
		leftInt, leftOK := left.Value.(int64)
		rightInt, rightOK := right.Value.(int64)
		if !leftOK || !rightOK {
			return nil, false, nil
		}
		value, err := intOp(leftInt, rightInt)
		return newEvaluationResult(ValueTypeInteger, value), true, err
	}

	leftFloat, leftOK := fastFloatOperand(left)
	rightFloat, rightOK := fastFloatOperand(right)
	if !leftOK || !rightOK {
		return nil, false, nil
	}
	value, err := floatOp(leftFloat, rightFloat)
	return newEvaluationResult(ValueTypeFloat, value), true, err
}

func fastFloatOperand(result *EvaluationResult) (float64, bool) {
	switch result.Type {
	case ValueTypeInteger:
		value, ok := result.Value.(int64)
		return float64(value), ok
	case ValueTypeFloat:
		value, ok := result.Value.(float64)
		return value, ok
	default:
		return 0, false
	}
}

func evaluateNumericBinary(
	left, right *EvaluationResult,
	name string,
	intOp integerBinaryOp,
	floatOp floatBinaryOp,
) (*EvaluationResult, error) {
	leftNumber, rightNumber, err := numericOperands(left, right)
	if err != nil {
		return nil, diagnosticError(CodeTypeMismatch, fmt.Sprintf("cannot perform %s %s and %s", name, left.Type, right.Type))
	}

	if !leftNumber.isFloat && !rightNumber.isFloat {
		value, err := intOp(leftNumber.intVal, rightNumber.intVal)
		if err != nil {
			return nil, err
		}
		return newEvaluationResult(ValueTypeInteger, value), nil
	}

	value, err := floatOp(leftNumber.floatVal, rightNumber.floatVal)
	if err != nil {
		return nil, err
	}
	return newEvaluationResult(ValueTypeFloat, value), nil
}

func numericOperands(left, right *EvaluationResult) (numericResult, numericResult, error) {
	leftNumber, err := numericFromResult(left)
	if err != nil {
		return numericResult{}, numericResult{}, err
	}
	rightNumber, err := numericFromResult(right)
	if err != nil {
		return numericResult{}, numericResult{}, err
	}
	return leftNumber, rightNumber, nil
}

func numericFromResult(result *EvaluationResult) (numericResult, error) {
	switch result.Type {
	case ValueTypeInteger:
		value, err := toInt(result.Value)
		return numericResult{intVal: value, floatVal: float64(value)}, err
	case ValueTypeFloat:
		value, err := toFloat(result.Value)
		return numericResult{isFloat: true, floatVal: value}, err
	default:
		return numericResult{}, fmt.Errorf("%s is not numeric", result.Type)
	}
}

func addInts(left, right int64) (int64, error) {
	return left + right, nil
}

func addFloats(left, right float64) (float64, error) {
	return left + right, nil
}

func subtractInts(left, right int64) (int64, error) {
	return left - right, nil
}

func subtractFloats(left, right float64) (float64, error) {
	return left - right, nil
}

func multiplyInts(left, right int64) (int64, error) {
	return left * right, nil
}

func multiplyFloats(left, right float64) (float64, error) {
	return left * right, nil
}

func divideInts(left, right int64) (int64, error) {
	if right == 0 {
		return 0, errors.New("division by zero")
	}
	return left / right, nil
}

func divideFloats(left, right float64) (float64, error) {
	if right == 0 {
		return 0, errors.New("division by zero")
	}
	return left / right, nil
}

func evaluateIsEqualOp(left, right *EvaluationResult) (*EvaluationResult, error) {
	if left.Type != right.Type {
		return newEvaluationResult(ValueTypeBool, false), nil
	}

	equal, err := valuesEqual(left.Type, left.Value, right.Value)
	if err != nil {
		return nil, err
	}
	return newEvaluationResult(ValueTypeBool, equal), nil
}

func evaluateIsNotEqualOp(left, right *EvaluationResult) (*EvaluationResult, error) {
	result, err := evaluateIsEqualOp(left, right)
	if err != nil {
		return nil, err
	}
	return newEvaluationResult(ValueTypeBool, !result.Value.(bool)), nil
}

type equalityEvaluator func(left, right any) (bool, error)

var equalityEvaluators = map[string]equalityEvaluator{
	ValueTypeInteger: equalIntegers,
	ValueTypeFloat:   equalFloats,
	ValueTypeBool:    equalBools,
	ValueTypeString:  equalStrings,
	ValueTypeDate:    equalDates,
	ValueTypeDecimal: equalDecimals,
	ValueTypeMoney:   equalMoney,
}

func valuesEqual(valueType string, left, right any) (bool, error) {
	evaluator, ok := equalityEvaluators[valueType]
	if !ok {
		return false, fmt.Errorf("cannot perform equality comparison on type %s", valueType)
	}
	return evaluator(left, right)
}

func equalIntegers(left, right any) (bool, error) {
	leftInt, err := toInt(left)
	if err != nil {
		return false, err
	}
	rightInt, err := toInt(right)
	return leftInt == rightInt, err
}

func equalFloats(left, right any) (bool, error) {
	leftFloat, err := toFloat(left)
	if err != nil {
		return false, err
	}
	rightFloat, err := toFloat(right)
	return math.Abs(leftFloat-rightFloat) < floatEqualityTolerance, err
}

func equalBools(left, right any) (bool, error) {
	leftBool, err := boolValue(left)
	if err != nil {
		return false, err
	}
	rightBool, err := boolValue(right)
	return leftBool == rightBool, err
}

func equalStrings(left, right any) (bool, error) {
	return left.(string) == right.(string), nil
}

func equalDates(left, right any) (bool, error) {
	leftDate, rightDate, err := datePair(left, right)
	return leftDate.Equal(rightDate), err
}

func equalDecimals(left, right any) (bool, error) {
	leftDecimal, err := decimalFromAny(left)
	if err != nil {
		return false, err
	}
	rightDecimal, err := decimalFromAny(right)
	return leftDecimal.Cmp(rightDecimal) == 0, err
}

func equalMoney(left, right any) (bool, error) {
	leftMoney, ok := left.(Money)
	if !ok {
		return false, fmt.Errorf(errTypeAssertionMoney)
	}
	rightMoney, ok := right.(Money)
	if !ok {
		return false, fmt.Errorf(errTypeAssertionMoney)
	}
	return leftMoney.Currency == rightMoney.Currency && leftMoney.Amount.Cmp(rightMoney.Amount) == 0, nil
}

func evaluateRelationalOp(left, right *EvaluationResult, op string, pos int) (*EvaluationResult, error) {
	if left.Type == ValueTypeDate && right.Type == ValueTypeDate {
		return evaluateDateRelationalOp(left.Value, right.Value, op, pos)
	}
	if result, ok, err := evaluateDecimalOrMoneyRelational(left, right, op, pos); ok || err != nil {
		return result, err
	}
	if left.Type == ValueTypeString || right.Type == ValueTypeString {
		return nil, fmt.Errorf("string comparison for operator %s at position %d not allowed", op, pos)
	}

	leftFloat, err := toFloat(left.Value)
	if err != nil {
		return nil, fmt.Errorf("comparison error: %v at position %d", err, pos)
	}
	rightFloat, err := toFloat(right.Value)
	if err != nil {
		return nil, fmt.Errorf("comparison error: %v at position %d", err, pos)
	}

	result, err := compareFloat(leftFloat, rightFloat, op)
	if err != nil {
		return nil, fmt.Errorf("%w at position %d", err, pos)
	}
	return newEvaluationResult(ValueTypeBool, result), nil
}

func evaluateDateRelationalOp(left, right any, op string, pos int) (*EvaluationResult, error) {
	leftDate, rightDate, err := datePair(left, right)
	if err != nil {
		return nil, fmt.Errorf("%s at position %d", err, pos)
	}

	result, err := compareDate(leftDate, rightDate, op)
	if err != nil {
		return nil, fmt.Errorf("%w at position %d", err, pos)
	}
	return newEvaluationResult(ValueTypeBool, result), nil
}

func datePair(left, right any) (time.Time, time.Time, error) {
	leftDate, ok := left.(time.Time)
	if !ok {
		return time.Time{}, time.Time{}, errors.New(errTypeAssertionDate)
	}
	rightDate, ok := right.(time.Time)
	if !ok {
		return time.Time{}, time.Time{}, errors.New(errTypeAssertionDate)
	}
	return leftDate, rightDate, nil
}

func compareFloat(left, right float64, op string) (bool, error) {
	switch op {
	case "<":
		return left < right, nil
	case "<=":
		return left <= right, nil
	case ">":
		return left > right, nil
	case ">=":
		return left >= right, nil
	default:
		return false, fmt.Errorf("unknown comparison operator %s", op)
	}
}

func compareDate(left, right time.Time, op string) (bool, error) {
	switch op {
	case "<":
		return left.Before(right), nil
	case "<=":
		return left.Before(right) || left.Equal(right), nil
	case ">":
		return left.After(right), nil
	case ">=":
		return left.After(right) || left.Equal(right), nil
	default:
		return false, fmt.Errorf("unknown comparison operator %s", op)
	}
}
