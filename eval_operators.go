package sel

import (
	"errors"
	"fmt"
	"math"
	"time"
)

type numericResult struct {
	isFloat  bool
	intVal   int64
	floatVal float64
}

type integerBinaryOp func(left, right int64) (int64, error)
type floatBinaryOp func(left, right float64) (float64, error)

func evaluatePlusOp(state *evalState, left, right *EvaluationResult) (*EvaluationResult, error) {
	if left.Type == ValueTypeString || right.Type == ValueTypeString {
		return evaluateStringConcat(left, right)
	}
	if result, ok, err := evaluateFastNumericBinary(left, right, addInts, addFloats); ok || err != nil {
		return result, err
	}
	if result, ok, err := evaluateDecimalOrMoneyBinaryLimited(state, left, right, TokenPlus); ok || err != nil {
		return result, err
	}
	return evaluateNumericBinary(left, right, "addition", addInts, addFloats)
}

func evaluateMinusOp(state *evalState, left, right *EvaluationResult) (*EvaluationResult, error) {
	if result, ok, err := evaluateFastNumericBinary(left, right, subtractInts, subtractFloats); ok || err != nil {
		return result, err
	}
	if result, ok, err := evaluateDecimalOrMoneyBinaryLimited(state, left, right, TokenMinus); ok || err != nil {
		return result, err
	}
	return evaluateNumericBinary(left, right, "subtraction", subtractInts, subtractFloats)
}

func evaluateMultiplyOp(state *evalState, left, right *EvaluationResult) (*EvaluationResult, error) {
	if result, ok, err := evaluateFastNumericBinary(left, right, multiplyInts, multiplyFloats); ok || err != nil {
		return result, err
	}
	if result, ok, err := evaluateDecimalOrMoneyBinaryLimited(state, left, right, TokenMultiply); ok || err != nil {
		return result, err
	}
	return evaluateNumericBinary(left, right, "multiplication", multiplyInts, multiplyFloats)
}

// evaluateDivideOp implements SEL's division semantics:
//   - int / int yields an EXACT decimal (7 / 2 == 3.5, 6 / 3 == 2), never a
//     truncated integer. Use the intDiv builtin for truncating integer division.
//   - if either operand is a float the result stays float (approximate math the
//     user opted into).
//   - decimal/money operands fall through to the exact decimal/money path.
func evaluateDivideOp(state *evalState, left, right *EvaluationResult) (*EvaluationResult, error) {
	if isNumericValueType(left.Type) && isNumericValueType(right.Type) {
		return evaluateNumericDivide(left, right)
	}
	if result, ok, err := evaluateDecimalOrMoneyBinaryLimited(state, left, right, TokenDivide); ok || err != nil {
		return result, err
	}
	return nil, diagnosticError(
		CodeTypeMismatch,
		fmt.Sprintf("cannot perform division %s and %s", left.Type, right.Type),
	)
}

func isNumericValueType(valueType string) bool {
	return valueType == ValueTypeInteger || valueType == ValueTypeFloat
}

func evaluateNumericDivide(left, right *EvaluationResult) (*EvaluationResult, error) {
	leftNumber, rightNumber, err := numericOperands(left, right)
	if err != nil {
		return nil, diagnosticError(
			CodeTypeMismatch,
			fmt.Sprintf("cannot perform division %s and %s", left.Type, right.Type),
		)
	}
	if leftNumber.isFloat || rightNumber.isFloat {
		value, err := divideFloats(leftNumber.floatVal, rightNumber.floatVal)
		if err != nil {
			return nil, err
		}
		return newEvaluationResult(ValueTypeFloat, value), nil
	}
	return exactIntegerDivide(leftNumber.intVal, rightNumber.intVal)
}

// exactIntegerDivide divides two integers as exact rationals, always returning a
// decimal so the result type is consistent regardless of whether it is integral.
func exactIntegerDivide(left, right int64) (*EvaluationResult, error) {
	if right == 0 {
		return nil, divisionByZeroError()
	}
	quotient, err := decimalFromInt(left).Div(decimalFromInt(right))
	if err != nil {
		return nil, err
	}
	return newEvaluationResult(ValueTypeDecimal, quotient), nil
}

// evaluateIntDivFunction implements intDiv(a, b): explicit truncating integer
// division. Both arguments must be integers; it errors on division by zero and
// on the MinInt64 / -1 overflow case.
func evaluateIntDivFunction(node *FunctionCallNode, context *evalState) (*EvaluationResult, error) {
	if err := requireArgumentCount(node, FunctionIntDiv, argCountTwo); err != nil {
		return nil, err
	}
	dividend, err := integerFunctionArgument(node, context, 0, "dividend")
	if err != nil {
		return nil, err
	}
	divisor, err := integerFunctionArgument(node, context, 1, "divisor")
	if err != nil {
		return nil, err
	}
	quotient, err := truncatedIntegerDivide(dividend, divisor)
	if err != nil {
		return nil, err
	}
	return newEvaluationResult(ValueTypeInteger, quotient), nil
}

func truncatedIntegerDivide(dividend, divisor int64) (int64, error) {
	if divisor == 0 {
		return 0, divisionByZeroError()
	}
	if dividend == math.MinInt64 && divisor == -1 {
		return 0, integerOverflowError("division")
	}
	return dividend / divisor, nil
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
		return nil, diagnosticError(
			CodeTypeMismatch,
			fmt.Sprintf("cannot perform %s %s and %s", name, left.Type, right.Type),
		)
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

// addInts adds two int64 values, returning a deterministic overflow error
// instead of silently wrapping when the result exceeds the int64 range.
func addInts(left, right int64) (int64, error) {
	sum := left + right
	if (right > 0 && sum < left) || (right < 0 && sum > left) {
		return 0, integerOverflowError("addition")
	}
	return sum, nil
}

func addFloats(left, right float64) (float64, error) {
	return finiteFloatArithmetic(left + right)
}

// subtractInts subtracts two int64 values with an int64 overflow check.
func subtractInts(left, right int64) (int64, error) {
	diff := left - right
	if (right < 0 && diff < left) || (right > 0 && diff > left) {
		return 0, integerOverflowError("subtraction")
	}
	return diff, nil
}

func subtractFloats(left, right float64) (float64, error) {
	return finiteFloatArithmetic(left - right)
}

// multiplyInts multiplies two int64 values with an int64 overflow check. The
// MinInt64 * -1 case is handled explicitly because the verifying division would
// itself overflow (and panic) for that pair.
func multiplyInts(left, right int64) (int64, error) {
	if left == 0 || right == 0 {
		return 0, nil
	}
	if (left == math.MinInt64 && right == -1) || (right == math.MinInt64 && left == -1) {
		return 0, integerOverflowError("multiplication")
	}
	product := left * right
	if product/right != left {
		return 0, integerOverflowError("multiplication")
	}
	return product, nil
}

func multiplyFloats(left, right float64) (float64, error) {
	return finiteFloatArithmetic(left * right)
}

func divideFloats(left, right float64) (float64, error) {
	if right == 0 {
		return 0, divisionByZeroError()
	}
	return finiteFloatArithmetic(left / right)
}

// integerOverflowError reports an int64 overflow deterministically using the
// NUMERIC_OVERFLOW diagnostic code.
func integerOverflowError(operation string) error {
	return DiagnosticError{Code: CodeNumericOverflow, Message: "integer " + operation + " overflow"}
}

// divisionByZeroError is the shared diagnostic returned for any division or
// modulo whose divisor is zero.
func divisionByZeroError() error {
	return diagnosticError(CodeInvalidArgument, "division by zero")
}

// finiteFloatArithmetic backstops float arithmetic: finite operands can still
// overflow to ±Inf (and Inf-Inf style operations can yield NaN), which must
// never escape SEL as a value.
func finiteFloatArithmetic(value float64) (float64, error) {
	if math.IsInf(value, 0) || math.IsNaN(value) {
		return 0, DiagnosticError{Code: CodeNumericOverflow, Message: "float arithmetic overflow"}
	}
	return value, nil
}

func evaluateIsEqualOp(left, right *EvaluationResult) (*EvaluationResult, error) {
	// integer and decimal compare numerically so exact division stays consistent
	// with equality: 1 / 3 * 3 == 1 is true. Money stays currency-strict and
	// float equality stays strict-typed.
	if isIntegerDecimalPair(left, right) {
		equal, err := equalDecimals(left.Value, right.Value)
		if err != nil {
			return nil, err
		}
		return newEvaluationResult(ValueTypeBool, equal), nil
	}
	if left.Type != right.Type {
		return newEvaluationResult(ValueTypeBool, false), nil
	}

	equal, err := valuesEqual(left.Type, left.Value, right.Value)
	if err != nil {
		return nil, err
	}
	return newEvaluationResult(ValueTypeBool, equal), nil
}

func isIntegerDecimalPair(left, right *EvaluationResult) bool {
	return (left.Type == ValueTypeInteger && right.Type == ValueTypeDecimal) ||
		(left.Type == ValueTypeDecimal && right.Type == ValueTypeInteger)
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

// equalFloats compares floats using exact IEEE-754 equality with no tolerance;
// a tolerance would make == non-transitive. Prefer the decimal type when exact
// equality of computed values matters.
func equalFloats(left, right any) (bool, error) {
	leftFloat, err := toFloat(left)
	if err != nil {
		return false, err
	}
	rightFloat, err := toFloat(right)
	return leftFloat == rightFloat, err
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
