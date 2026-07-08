package sel

import "fmt"

// evaluateDecimalOrMoneyBinaryLimited performs decimal/money arithmetic and
// enforces MaxDecimalBits on the produced value; a nil or unlimited state
// skips the check.
func evaluateDecimalOrMoneyBinaryLimited(
	state *evalState,
	left, right *EvaluationResult,
	op TokenType,
) (*EvaluationResult, bool, error) {
	if left.Type == ValueTypeMoney || right.Type == ValueTypeMoney {
		if err := rejectFloatMix(left, right); err != nil {
			return nil, true, err
		}
		result, err := evaluateMoneyBinary(left, right, op)
		return result, true, firstError(err, enforceResultDecimalBits(state, result))
	}
	if left.Type == ValueTypeDecimal || right.Type == ValueTypeDecimal {
		if err := rejectFloatMix(left, right); err != nil {
			return nil, true, err
		}
		result, err := evaluateDecimalBinary(left, right, op)
		return result, true, firstError(err, enforceResultDecimalBits(state, result))
	}
	return nil, false, nil
}

// rejectFloatMix forbids implicit float mixing with the exact decimal/money
// domain; bridge explicitly with decimal(x).
func rejectFloatMix(left, right *EvaluationResult) error {
	if left.Type == ValueTypeFloat || right.Type == ValueTypeFloat {
		return diagnosticError(
			CodeTypeMismatch,
			"cannot mix float with decimal or money; convert with decimal(x)",
		)
	}
	return nil
}

// enforceResultDecimalBits applies MaxDecimalBits to a decimal or money result.
// It is safe to call with a nil state or nil result.
func enforceResultDecimalBits(state *evalState, result *EvaluationResult) error {
	if state == nil || result == nil {
		return nil
	}
	maxBits := state.shared.limits.MaxDecimalBits
	switch result.Type {
	case ValueTypeDecimal:
		if decimal, ok := decimalValue(result.Value); ok {
			return checkDecimalBits(decimal, maxBits)
		}
	case ValueTypeMoney:
		if money, ok := result.Value.(Money); ok {
			return checkDecimalBits(money.Amount, maxBits)
		}
	}
	return nil
}

// firstError returns err if non-nil, otherwise enforcement: a computation error
// takes precedence over a size check.
func firstError(err, enforcement error) error {
	if err != nil {
		return err
	}
	return enforcement
}

func evaluateDecimalBinary(left, right *EvaluationResult, op TokenType) (*EvaluationResult, error) {
	leftDecimal, err := decimalFromEvaluationResult(left)
	if err != nil {
		return nil, err
	}
	rightDecimal, err := decimalFromEvaluationResult(right)
	if err != nil {
		return nil, err
	}

	switch op {
	case TokenPlus:
		return newEvaluationResult(ValueTypeDecimal, leftDecimal.Add(rightDecimal)), nil
	case TokenMinus:
		return newEvaluationResult(ValueTypeDecimal, leftDecimal.Sub(rightDecimal)), nil
	case TokenMultiply:
		return newEvaluationResult(ValueTypeDecimal, leftDecimal.Mul(rightDecimal)), nil
	case TokenDivide:
		value, err := leftDecimal.Div(rightDecimal)
		return newEvaluationResult(ValueTypeDecimal, value), err
	default:
		return nil, fmt.Errorf("unsupported decimal operator %s", op)
	}
}

type moneyOperands struct {
	left         *EvaluationResult
	right        *EvaluationResult
	leftMoney    Money
	rightMoney   Money
	leftIsMoney  bool
	rightIsMoney bool
}

func newMoneyOperands(left, right *EvaluationResult) moneyOperands {
	leftMoney, leftIsMoney := left.Value.(Money)
	rightMoney, rightIsMoney := right.Value.(Money)
	return moneyOperands{
		left:         left,
		right:        right,
		leftMoney:    leftMoney,
		rightMoney:   rightMoney,
		leftIsMoney:  leftIsMoney,
		rightIsMoney: rightIsMoney,
	}
}

func evaluateMoneyBinary(left, right *EvaluationResult, op TokenType) (*EvaluationResult, error) {
	operands := newMoneyOperands(left, right)

	switch op {
	case TokenPlus, TokenMinus:
		return addOrSubtractMoney(operands, op)
	case TokenMultiply:
		return multiplyMoney(operands)
	case TokenDivide:
		return divideMoney(operands)
	default:
		return nil, fmt.Errorf("unsupported money operator %s", op)
	}
}

func addOrSubtractMoney(operands moneyOperands, op TokenType) (*EvaluationResult, error) {
	if !operands.leftIsMoney || !operands.rightIsMoney {
		return nil, fmt.Errorf("money %s requires money operands", getOperatorSymbol(op))
	}
	if err := operands.leftMoney.assertSameCurrency(operands.rightMoney); err != nil {
		return nil, err
	}
	if op == TokenPlus {
		return newEvaluationResult(ValueTypeMoney, Money{
			Amount:   operands.leftMoney.Amount.Add(operands.rightMoney.Amount),
			Currency: operands.leftMoney.Currency,
		}), nil
	}
	return newEvaluationResult(ValueTypeMoney, Money{
		Amount:   operands.leftMoney.Amount.Sub(operands.rightMoney.Amount),
		Currency: operands.leftMoney.Currency,
	}), nil
}

func multiplyMoney(operands moneyOperands) (*EvaluationResult, error) {
	if operands.leftIsMoney && operands.rightIsMoney {
		return nil, fmt.Errorf("cannot multiply money by money")
	}
	if operands.leftIsMoney {
		rightDecimal, err := decimalFromEvaluationResult(operands.right)
		if err != nil {
			return nil, err
		}
		return newEvaluationResult(ValueTypeMoney, Money{
			Amount:   operands.leftMoney.Amount.Mul(rightDecimal),
			Currency: operands.leftMoney.Currency,
		}), nil
	}
	leftDecimal, err := decimalFromEvaluationResult(operands.left)
	if err != nil {
		return nil, err
	}
	return newEvaluationResult(ValueTypeMoney, Money{
		Amount:   operands.rightMoney.Amount.Mul(leftDecimal),
		Currency: operands.rightMoney.Currency,
	}), nil
}

func divideMoney(operands moneyOperands) (*EvaluationResult, error) {
	if operands.leftIsMoney && operands.rightIsMoney {
		if err := operands.leftMoney.assertSameCurrency(operands.rightMoney); err != nil {
			return nil, err
		}
		value, err := operands.leftMoney.Amount.Div(operands.rightMoney.Amount)
		return newEvaluationResult(ValueTypeDecimal, value), err
	}
	if operands.leftIsMoney {
		rightDecimal, err := decimalFromEvaluationResult(operands.right)
		if err != nil {
			return nil, err
		}
		value, err := operands.leftMoney.Amount.Div(rightDecimal)
		return newEvaluationResult(ValueTypeMoney, Money{Amount: value, Currency: operands.leftMoney.Currency}), err
	}
	if operands.rightIsMoney {
		return nil, fmt.Errorf("cannot divide non-money by money")
	}
	return nil, fmt.Errorf("money division requires a money operand")
}

func decimalFromEvaluationResult(result *EvaluationResult) (Decimal, error) {
	if result.Type == ValueTypeMoney {
		return Decimal{}, fmt.Errorf("money is not a scalar decimal")
	}
	return decimalFromAny(result.Value)
}

func evaluateDecimalOrMoneyRelational(
	left, right *EvaluationResult,
	op string,
	pos int,
) (*EvaluationResult, bool, error) {
	if left.Type == ValueTypeMoney || right.Type == ValueTypeMoney {
		if err := rejectFloatMix(left, right); err != nil {
			return nil, true, err
		}
		result, err := compareMoneyResults(left, right, op, pos)
		return result, true, err
	}
	if left.Type == ValueTypeDecimal || right.Type == ValueTypeDecimal {
		if err := rejectFloatMix(left, right); err != nil {
			return nil, true, err
		}
		result, err := compareDecimalResults(left, right, op, pos)
		return result, true, err
	}
	return nil, false, nil
}

func compareDecimalResults(left, right *EvaluationResult, op string, pos int) (*EvaluationResult, error) {
	leftDecimal, err := decimalFromEvaluationResult(left)
	if err != nil {
		return nil, fmt.Errorf("comparison error: %v at position %d", err, pos)
	}
	rightDecimal, err := decimalFromEvaluationResult(right)
	if err != nil {
		return nil, fmt.Errorf("comparison error: %v at position %d", err, pos)
	}
	return newEvaluationResult(ValueTypeBool, compareCmp(leftDecimal.Cmp(rightDecimal), op)), nil
}

func compareMoneyResults(left, right *EvaluationResult, op string, pos int) (*EvaluationResult, error) {
	leftMoney, ok := left.Value.(Money)
	if !ok {
		return nil, fmt.Errorf("comparison error: left operand is not money at position %d", pos)
	}
	rightMoney, ok := right.Value.(Money)
	if !ok {
		return nil, fmt.Errorf("comparison error: right operand is not money at position %d", pos)
	}
	if err := leftMoney.assertSameCurrency(rightMoney); err != nil {
		return nil, fmt.Errorf("comparison error: %v at position %d", err, pos)
	}
	return newEvaluationResult(ValueTypeBool, compareCmp(leftMoney.Amount.Cmp(rightMoney.Amount), op)), nil
}

func compareCmp(cmp int, op string) bool {
	switch op {
	case "<":
		return cmp < 0
	case "<=":
		return cmp <= 0
	case ">":
		return cmp > 0
	case ">=":
		return cmp >= 0
	default:
		return false
	}
}
