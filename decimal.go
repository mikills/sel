package sel

import (
	"errors"
	"fmt"
	"math/big"
	"strings"
)

type Decimal struct {
	value *big.Rat
}

type RoundingMode string

const (
	RoundHalfAwayFromZero RoundingMode = "halfAwayFromZero"
	RoundHalfEven         RoundingMode = "halfEven"
	RoundTowardZero       RoundingMode = "towardZero"
	RoundAwayFromZero     RoundingMode = "awayFromZero"
	RoundFloor            RoundingMode = "floor"
	RoundCeil             RoundingMode = "ceil"
)

func NewDecimalFromString(input string) (Decimal, error) {
	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return Decimal{}, errors.New("empty decimal string")
	}
	value, ok := new(big.Rat).SetString(trimmed)
	if !ok {
		return Decimal{}, fmt.Errorf("invalid decimal %q", input)
	}
	return Decimal{value: value}, nil
}

func decimalFromInt(value int64) Decimal {
	return Decimal{value: new(big.Rat).SetInt64(value)}
}

func decimalFromFloat(value float64) (Decimal, error) {
	decimal, ok := new(big.Rat).SetString(fmt.Sprintf("%.17g", value))
	if !ok {
		return Decimal{}, fmt.Errorf("invalid float decimal %v", value)
	}
	return Decimal{value: decimal}, nil
}

// Mixed decimal operations preserve the exact stored binary value.
func decimalOperand(value any) (Decimal, error) {
	if f, ok := floatValue(value); ok {
		if err := requireFiniteFloat(f); err != nil {
			return Decimal{}, err
		}
		return Decimal{value: new(big.Rat).SetFloat64(f)}, nil
	}
	return decimalFromAny(value)
}

func decimalFromAny(value any) (Decimal, error) {
	if decimal, ok := decimalValue(value); ok {
		return decimal, nil
	}
	if stringValue, ok := value.(string); ok {
		return NewDecimalFromString(stringValue)
	}
	if decimal, ok := decimalFromInteger(value); ok {
		return decimal, nil
	}
	if floatVal, ok := floatValue(value); ok {
		return decimalFromFloat(floatVal)
	}
	return Decimal{}, fmt.Errorf("cannot convert %T to decimal", value)
}

func decimalValue(value any) (Decimal, bool) {
	switch v := value.(type) {
	case Decimal:
		return v, true
	case *Decimal:
		if v == nil {
			return Decimal{}, false
		}
		return *v, true
	default:
		return Decimal{}, false
	}
}

func decimalFromInteger(value any) (Decimal, bool) {
	if intVal, ok := signedIntegerValue(value); ok {
		return decimalFromInt(intVal), true
	}
	if uintVal, ok := unsignedIntegerValue(value); ok {
		return Decimal{value: new(big.Rat).SetUint64(uintVal)}, true
	}
	return Decimal{}, false
}

// bitLen reports the size of the underlying rational as the larger of its
// numerator and denominator bit lengths. Exact rationals stay correct under
// repeated multiply/divide, but their numerator and denominator can grow
// without bound; bitLen is the metric bounded by Limits.MaxDecimalBits.
func (d Decimal) bitLen() int {
	if d.value == nil {
		return 0
	}
	num := d.value.Num().BitLen()
	den := d.value.Denom().BitLen()
	if num > den {
		return num
	}
	return den
}

// checkDecimalBits enforces Limits.MaxDecimalBits on a single decimal. A
// non-positive maxBits means "unlimited". Exceeding the cap yields the standard
// LIMIT_EXCEEDED LimitError so decimal growth is metered like every other
// resource.
func checkDecimalBits(d Decimal, maxBits int) error {
	if maxBits <= 0 {
		return nil
	}
	if bits := d.bitLen(); bits > maxBits {
		return limitExceeded("decimal size exceeded", maxBits, bits)
	}
	return nil
}

func (d Decimal) rat() *big.Rat {
	if d.value == nil {
		return new(big.Rat)
	}
	return new(big.Rat).Set(d.value)
}

// Rat returns a copy of the decimal's exact rational value for plugin math that
// operates on math/big rationals (finance rate/ratio helpers).
func (d Decimal) Rat() *big.Rat {
	return d.rat()
}

// NewDecimalFromRat builds a Decimal from an exact rational.
func NewDecimalFromRat(value *big.Rat) Decimal {
	return decimalFromRat(value)
}

func decimalFromRat(value *big.Rat) Decimal {
	if value == nil {
		return Decimal{value: new(big.Rat)}
	}
	return Decimal{value: new(big.Rat).Set(value)}
}

func (d Decimal) Add(other Decimal) Decimal {
	return Decimal{value: new(big.Rat).Add(d.rat(), other.rat())}
}

func (d Decimal) Sub(other Decimal) Decimal {
	return Decimal{value: new(big.Rat).Sub(d.rat(), other.rat())}
}

func (d Decimal) Mul(other Decimal) Decimal {
	return Decimal{value: new(big.Rat).Mul(d.rat(), other.rat())}
}

func (d Decimal) Div(other Decimal) (Decimal, error) {
	if other.Sign() == 0 {
		return Decimal{}, errors.New("division by zero")
	}
	return Decimal{value: new(big.Rat).Quo(d.rat(), other.rat())}, nil
}

func (d Decimal) Cmp(other Decimal) int {
	return d.rat().Cmp(other.rat())
}

func (d Decimal) Sign() int {
	return d.rat().Sign()
}

func (d Decimal) String() string {
	return d.StringFixed(10)
}

func (d Decimal) StringFixed(scale int) string {
	if scale < 0 {
		scale = 0
	}
	rounded := d.Round(scale, RoundHalfAwayFromZero)
	text := rounded.rat().FloatString(scale)
	if scale == 0 {
		return text
	}
	return strings.TrimRight(strings.TrimRight(text, "0"), ".")
}

func (d Decimal) Round(scale int, mode RoundingMode) Decimal {
	if scale < 0 {
		scale = 0
	}
	factor := pow10Rat(scale)
	scaled := new(big.Rat).Mul(d.rat(), factor)
	rounded := roundRatToInt(scaled, mode)
	return Decimal{value: new(big.Rat).Quo(new(big.Rat).SetInt(rounded), factor)}
}

func pow10Rat(scale int) *big.Rat {
	factor := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(scale)), nil)
	return new(big.Rat).SetInt(factor)
}

type roundingParts struct {
	quotient *big.Int
	sign     int
	cmpHalf  int
}

func roundRatToInt(value *big.Rat, mode RoundingMode) *big.Int {
	parts, exact := newRoundingParts(value)
	if exact {
		return parts.quotient
	}
	if shouldIncrementRoundedInteger(parts, mode) {
		return addSign(parts.quotient, parts.sign)
	}
	return parts.quotient
}

func newRoundingParts(value *big.Rat) (roundingParts, bool) {
	num := new(big.Int).Set(value.Num())
	den := new(big.Int).Set(value.Denom())
	quotient, remainder := new(big.Int).QuoRem(num, den, new(big.Int))
	if remainder.Sign() == 0 {
		return roundingParts{quotient: quotient}, true
	}

	absRemainder := new(big.Int).Abs(remainder)
	doubleRemainder := new(big.Int).Lsh(absRemainder, 1)
	return roundingParts{
		quotient: quotient,
		sign:     value.Sign(),
		cmpHalf:  doubleRemainder.Cmp(den),
	}, false
}

func shouldIncrementRoundedInteger(parts roundingParts, mode RoundingMode) bool {
	if increment, ok := roundingIncrements[mode]; ok {
		return increment(parts)
	}
	return parts.cmpHalf >= 0
}

type roundingIncrement func(parts roundingParts) bool

var roundingIncrements = map[RoundingMode]roundingIncrement{
	RoundTowardZero:   func(roundingParts) bool { return false },
	RoundAwayFromZero: func(roundingParts) bool { return true },
	RoundFloor:        func(parts roundingParts) bool { return parts.sign < 0 },
	RoundCeil:         func(parts roundingParts) bool { return parts.sign > 0 },
	RoundHalfEven: func(parts roundingParts) bool {
		return parts.cmpHalf > 0 || (parts.cmpHalf == 0 && parts.quotient.Bit(0) == 1)
	},
	RoundHalfAwayFromZero: func(parts roundingParts) bool { return parts.cmpHalf >= 0 },
}

func addSign(value *big.Int, sign int) *big.Int {
	if sign >= 0 {
		return new(big.Int).Add(value, big.NewInt(1))
	}
	return new(big.Int).Sub(value, big.NewInt(1))
}

type Money struct {
	Amount   Decimal
	Currency string
}

func NewMoney(amount Decimal, currency string) (Money, error) {
	code := strings.ToUpper(strings.TrimSpace(currency))
	if code == "" {
		return Money{}, errors.New("currency is required")
	}
	return Money{Amount: amount, Currency: code}, nil
}

func (m Money) String() string {
	return m.Currency + " " + m.Amount.StringFixed(2)
}

func (m Money) assertSameCurrency(other Money) error {
	if m.Currency != other.Currency {
		return diagnosticError(
			CodeCurrencyMismatch,
			fmt.Sprintf("currency mismatch: %s vs %s", m.Currency, other.Currency),
		)
	}
	return nil
}
