package eval

import "math"

func Sigmoid(x float64) float64 {
	return 1 / (1 + math.Exp(-x))
}

func Logit(p float64) float64 {
	return math.Log(p / (1 - p))
}

func Odds(p float64) float64 {
	return p / (1 - p)
}

func ProbabilityFromOdds(odds float64) float64 {
	return odds / (1 + odds)
}

func BayesUpdate(prior, likelihoodRatio float64) float64 {
	posteriorOdds := Odds(prior) * likelihoodRatio
	return ProbabilityFromOdds(posteriorOdds)
}

func BetaMean(alpha, beta float64) float64 {
	return alpha / (alpha + beta)
}

func BetaPosteriorAlpha(priorAlpha, successes float64) float64 {
	return priorAlpha + successes
}

func BetaPosteriorBeta(priorBeta, failures float64) float64 {
	return priorBeta + failures
}

func BetaBinomialPredictive(alpha, beta, trials float64) float64 {
	return trials * BetaMean(alpha, beta)
}

func NormalCDF(x, mean, stddev float64) float64 {
	z := (x - mean) / stddev
	return 0.5 * (1 + math.Erf(z/math.Sqrt2))
}

func ZScore(x, mean, stddev float64) float64 {
	return (x - mean) / stddev
}

func Log(value float64) float64 {
	return math.Log(value)
}

func Exp(value float64) float64 {
	return math.Exp(value)
}

func Pow(base, exponent float64) float64 {
	return math.Pow(base, exponent)
}
