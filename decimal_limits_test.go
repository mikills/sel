package sel

import (
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func decimalEvalResult(t *testing.T, text string) *EvaluationResult {
	t.Helper()
	decimal, err := NewDecimalFromString(text)
	require.NoError(t, err)
	return newEvaluationResult(ValueTypeDecimal, decimal)
}

func decimalBitsState(maxBits int) *evalState {
	return newEvalState(nil, resolveLimits(Limits{MaxDecimalBits: maxBits}), nil, nil)
}

func requireLimitExceeded(t *testing.T, err error) LimitError {
	t.Helper()
	require.Error(t, err)
	var limitErr LimitError
	require.True(t, errors.As(err, &limitErr))
	require.Equal(t, CodeLimitExceeded, limitErr.Code)
	require.Contains(t, limitErr.Message, "decimal size exceeded")
	return limitErr
}

// squaringProgram repeatedly squares a decimal, growing an exact rational past
// any small cap while staying under the step limit.
func squaringProgram(t *testing.T, maxBits int) *Program {
	t.Helper()
	var builder strings.Builder
	builder.WriteString(`var a = decimal("1.0000001")`)
	for range 20 {
		builder.WriteString("; var a = a * a")
	}
	builder.WriteString("; a")

	program, err := NewEngine(WithLimits(Limits{MaxDecimalBits: maxBits})).Compile(builder.String())
	require.NoError(t, err)
	return program
}

func TestMaxDecimalBits(t *testing.T) {
	t.Run("defaults", func(t *testing.T) {
		require.Equal(t, 4096, DefaultLimits().MaxDecimalBits)
		require.Equal(t, 4096, resolveLimits(Limits{}).MaxDecimalBits, "zero means default")
		require.Equal(t, 0, resolveLimits(Limits{MaxDecimalBits: -1}).MaxDecimalBits, "negative means unlimited")
		require.Equal(t, 512, resolveLimits(Limits{MaxDecimalBits: 512}).MaxDecimalBits, "positive is verbatim")
	})

	t.Run("bitlen and check", func(t *testing.T) {
		decimal, err := NewDecimalFromString("1.0000001")
		require.NoError(t, err)

		require.Positive(t, decimal.bitLen())
		require.NoError(t, checkDecimalBits(decimal, 0), "non-positive cap is unlimited")
		require.NoError(t, checkDecimalBits(decimal, -1), "negative cap is unlimited")
		require.NoError(t, checkDecimalBits(decimal, decimal.bitLen()), "at the cap is allowed")
		require.Error(t, checkDecimalBits(decimal, decimal.bitLen()-1), "over the cap is rejected")
	})

	t.Run("growth", func(t *testing.T) {
		// Repeated squaring (a*a, b*b, ...) inflates a big.Rat without language
		// loops, the shape a hostile expression uses to stay under the step limit.
		state := decimalBitsState(256)
		acc := decimalEvalResult(t, "1.0000001")

		var lastErr error
		for range 40 {
			next, ok, err := evaluateDecimalOrMoneyBinaryLimited(state, acc, acc, TokenMultiply)
			require.True(t, ok)
			if err != nil {
				lastErr = err
				break
			}
			acc = next
		}

		limitErr := requireLimitExceeded(t, lastErr)
		require.Equal(t, 256, limitErr.Limit)
		require.Greater(t, limitErr.Actual, 256)
	})

	t.Run("division grows denominator", func(t *testing.T) {
		// The denominator side is metered too: awkward divisors grow it without
		// touching the numerator's magnitude.
		state := decimalBitsState(128)
		acc := decimalEvalResult(t, "1")
		divisor := decimalEvalResult(t, "1.0000007")

		var lastErr error
		for range 200 {
			next, ok, err := evaluateDecimalOrMoneyBinaryLimited(state, acc, divisor, TokenDivide)
			require.True(t, ok)
			if err != nil {
				lastErr = err
				break
			}
			acc = next
		}
		requireLimitExceeded(t, lastErr)
	})

	t.Run("finance compounding under default", func(t *testing.T) {
		// A 360-period monthly compounding product passes comfortably under the
		// default cap: 4096 bits is generous for legitimate finance math.
		state := decimalBitsState(0)
		factor := decimalEvalResult(t, "1.004")
		acc := decimalEvalResult(t, "1")

		for range 360 {
			next, ok, err := evaluateDecimalOrMoneyBinaryLimited(state, acc, factor, TokenMultiply)
			require.True(t, ok)
			require.NoError(t, err, "legitimate 360-period compounding must not trip the cap")
			acc = next
		}

		decimal, ok := decimalValue(acc.Value)
		require.True(t, ok)
		require.Less(t, decimal.bitLen(), 4096, "the compounding factor should sit well under the cap")
	})

	t.Run("unlimited", func(t *testing.T) {
		// An explicit unlimited cap disables enforcement even for growth that trips
		// any positive cap.
		state := decimalBitsState(-1)
		acc := decimalEvalResult(t, "1.0000001")

		for range 10 {
			next, ok, err := evaluateDecimalOrMoneyBinaryLimited(state, acc, acc, TokenMultiply)
			require.True(t, ok)
			require.NoError(t, err)
			acc = next
		}
	})

	t.Run("nil state", func(t *testing.T) {
		// With no evalState there are no limits in scope, so growth is unbounded.
		acc := decimalEvalResult(t, "1.0000001")
		for range 10 {
			next, ok, err := evaluateDecimalOrMoneyBinaryLimited(nil, acc, acc, TokenMultiply)
			require.True(t, ok)
			require.NoError(t, err)
			acc = next
		}
	})

	t.Run("public api", func(t *testing.T) {
		program := squaringProgram(t, 128)
		_, err := program.Evaluate(nil)
		requireLimitExceeded(t, err)
	})

	t.Run("trace", func(t *testing.T) {
		program := squaringProgram(t, 128)
		_, _, err := program.EvaluateWithTrace(nil)
		requireLimitExceeded(t, err)
	})

	t.Run("builtin", func(t *testing.T) {
		// The decimal() builtin meters its produced value, not only arithmetic.
		long := "1." + strings.Repeat("1", 200)
		program, err := NewEngine(WithLimits(Limits{MaxDecimalBits: 128})).Compile(`decimal("` + long + `")`)
		require.NoError(t, err)

		_, err = program.Evaluate(nil)
		requireLimitExceeded(t, err)
	})

	t.Run("money", func(t *testing.T) {
		// Money arithmetic is metered on the underlying amount, not just decimals.
		state := decimalBitsState(256)

		amount, err := NewDecimalFromString("100.0000001")
		require.NoError(t, err)
		money, err := NewMoney(amount, "USD")
		require.NoError(t, err)
		acc := newEvaluationResult(ValueTypeMoney, money)
		factor := decimalEvalResult(t, "1.0000001")

		var lastErr error
		for range 60 {
			next, ok, err := evaluateDecimalOrMoneyBinaryLimited(state, acc, factor, TokenMultiply)
			require.True(t, ok)
			if err != nil {
				lastErr = err
				break
			}
			factor, ok, err = evaluateDecimalOrMoneyBinaryLimited(state, factor, factor, TokenMultiply)
			require.True(t, ok)
			if err != nil {
				lastErr = err
				break
			}
			acc = next
		}
		requireLimitExceeded(t, lastErr)
	})
}
