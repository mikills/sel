package calc

import (
	"errors"
	"math/big"
)

func RiskGrade(score int64) string {
	switch {
	case score >= 760:
		return "A"
	case score >= 720:
		return "B"
	case score >= 680:
		return "C"
	case score >= 640:
		return "D"
	case score >= 600:
		return "E"
	default:
		return "F"
	}
}

// Ratio is the guarded division behind DTI, LTV, and utilization. A nil or
// zero denominator is an error.
func Ratio(num, den *big.Rat) (*big.Rat, error) {
	if den == nil || den.Sign() == 0 {
		return nil, errors.New("division by zero")
	}
	return new(big.Rat).Quo(num, den), nil
}

// ExpectedLoss returns pd * lgd * ead.
func ExpectedLoss(pd, lgd, ead *big.Rat) *big.Rat {
	product := new(big.Rat).Mul(pd, lgd)
	return product.Mul(product, ead)
}
