package calc

import "math/big"

// ScaleByBasis converts a rate quoted in a coarser unit into its decimal
// fraction by dividing by the unit's basis (percent = 100, basis points =
// 10000). basis is a nonzero unit constant, so no zero guard is needed.
func ScaleByBasis(value *big.Rat, basis int64) *big.Rat {
	return new(big.Rat).Quo(value, new(big.Rat).SetInt64(basis))
}
