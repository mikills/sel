package finance

import (
	"github.com/mikills/sel"
	calc "github.com/mikills/sel/finance/calc"
)

func probabilityFunctions() []sel.FunctionSpec {
	decimal := sel.ValueTypeDecimal
	return []sel.FunctionSpec{
		{Name: FunctionSigmoid, MinArgs: argsOne, MaxArgs: argsOne, Result: decimal, Eval: evalSigmoid},
		{Name: FunctionLogit, MinArgs: argsOne, MaxArgs: argsOne, Result: decimal, Eval: evalLogit},
		{Name: FunctionOdds, MinArgs: argsOne, MaxArgs: argsOne, Result: decimal, Eval: evalOdds},
		{
			Name:    FunctionProbabilityFromOdds,
			MinArgs: argsOne,
			MaxArgs: argsOne,
			Result:  decimal,
			Eval:    evalProbabilityFromOdds,
		},
		{Name: FunctionBayesUpdate, MinArgs: argsTwo, MaxArgs: argsTwo, Result: decimal, Eval: evalBayesUpdate},
		{Name: FunctionBetaMean, MinArgs: argsTwo, MaxArgs: argsTwo, Result: decimal, Eval: evalBetaMean},
		{
			Name:    FunctionBetaPosteriorAlpha,
			MinArgs: argsTwo,
			MaxArgs: argsTwo,
			Result:  decimal,
			Eval:    evalBetaPosteriorAlpha,
		},
		{
			Name:    FunctionBetaPosteriorBeta,
			MinArgs: argsTwo,
			MaxArgs: argsTwo,
			Result:  decimal,
			Eval:    evalBetaPosteriorBeta,
		},
		{
			Name:    FunctionBetaBinomialPredictive,
			MinArgs: argsThree,
			MaxArgs: argsThree,
			Result:  decimal,
			Eval:    evalBetaBinomialPredictive,
		},
		{Name: FunctionNormalCDF, MinArgs: argsOne, MaxArgs: argsThree, Result: decimal, Eval: evalNormalCDF},
		{Name: FunctionZScore, MinArgs: argsThree, MaxArgs: argsThree, Result: decimal, Eval: evalZScore},
		{Name: FunctionLog, MinArgs: argsOne, MaxArgs: argsOne, Result: decimal, Eval: evalLog},
		{Name: FunctionExp, MinArgs: argsOne, MaxArgs: argsOne, Result: decimal, Eval: evalExp},
		{Name: FunctionPow, MinArgs: argsTwo, MaxArgs: argsTwo, Result: decimal, Eval: evalPow},
	}
}

func probabilityArg(args []sel.Value, index int, name string) (float64, error) {
	value, err := sel.FloatArg(args, index, name)
	if err != nil {
		return 0, err
	}
	if value <= 0 || value >= 1 {
		return 0, sel.InvalidArgument(name + " must be greater than 0 and less than 1")
	}
	return value, nil
}

func betaShapeArgs(args []sel.Value) (float64, float64, error) {
	alpha, err := positiveFloatArg(args, 0, "alpha")
	if err != nil {
		return 0, 0, err
	}
	beta, err := positiveFloatArg(args, 1, "beta")
	if err != nil {
		return 0, 0, err
	}
	return alpha, beta, nil
}

func evalSigmoid(args []sel.Value) (sel.Value, error) {
	x, err := sel.FloatArg(args, 0, "x")
	if err != nil {
		return sel.Value{}, err
	}
	return sel.NewDecimalValueFromFloat(calc.Sigmoid(x))
}

func evalLogit(args []sel.Value) (sel.Value, error) {
	p, err := probabilityArg(args, 0, "probability")
	if err != nil {
		return sel.Value{}, err
	}
	return sel.NewDecimalValueFromFloat(calc.Logit(p))
}

func evalOdds(args []sel.Value) (sel.Value, error) {
	p, err := probabilityArg(args, 0, "probability")
	if err != nil {
		return sel.Value{}, err
	}
	return sel.NewDecimalValueFromFloat(calc.Odds(p))
}

func evalProbabilityFromOdds(args []sel.Value) (sel.Value, error) {
	odds, err := sel.FloatArg(args, 0, "odds")
	if err != nil {
		return sel.Value{}, err
	}
	if odds < 0 {
		return sel.Value{}, sel.InvalidArgument("odds must be non-negative")
	}
	return sel.NewDecimalValueFromFloat(calc.ProbabilityFromOdds(odds))
}

func evalBayesUpdate(args []sel.Value) (sel.Value, error) {
	prior, err := probabilityArg(args, 0, "prior probability")
	if err != nil {
		return sel.Value{}, err
	}
	likelihoodRatio, err := sel.FloatArg(args, secondArg, "likelihood ratio")
	if err != nil {
		return sel.Value{}, err
	}
	if likelihoodRatio < 0 {
		return sel.Value{}, sel.InvalidArgument("likelihood ratio must be non-negative")
	}
	return sel.NewDecimalValueFromFloat(calc.BayesUpdate(prior, likelihoodRatio))
}

func evalBetaMean(args []sel.Value) (sel.Value, error) {
	alpha, beta, err := betaShapeArgs(args)
	if err != nil {
		return sel.Value{}, err
	}
	return sel.NewDecimalValueFromFloat(calc.BetaMean(alpha, beta))
}

func evalBetaPosteriorAlpha(args []sel.Value) (sel.Value, error) {
	priorAlpha, err := sel.FloatArg(args, 0, "prior alpha")
	if err != nil {
		return sel.Value{}, err
	}
	successes, err := sel.FloatArg(args, secondArg, "successes")
	if err != nil {
		return sel.Value{}, err
	}
	return sel.NewDecimalValueFromFloat(calc.BetaPosteriorAlpha(priorAlpha, successes))
}

func evalBetaPosteriorBeta(args []sel.Value) (sel.Value, error) {
	priorBeta, err := sel.FloatArg(args, 0, "prior beta")
	if err != nil {
		return sel.Value{}, err
	}
	failures, err := sel.FloatArg(args, secondArg, "failures")
	if err != nil {
		return sel.Value{}, err
	}
	return sel.NewDecimalValueFromFloat(calc.BetaPosteriorBeta(priorBeta, failures))
}

func evalBetaBinomialPredictive(args []sel.Value) (sel.Value, error) {
	alpha, beta, err := betaShapeArgs(args)
	if err != nil {
		return sel.Value{}, err
	}
	trials, err := sel.FloatArg(args, thirdArg, "trials")
	if err != nil {
		return sel.Value{}, err
	}
	if trials < 0 {
		return sel.Value{}, sel.InvalidArgument("trials must be non-negative")
	}
	return sel.NewDecimalValueFromFloat(calc.BetaBinomialPredictive(alpha, beta, trials))
}

func evalNormalCDF(args []sel.Value) (sel.Value, error) {
	x, err := sel.FloatArg(args, 0, "x")
	if err != nil {
		return sel.Value{}, err
	}
	mean := 0.0
	stddev := 1.0
	if len(args) >= argsTwo {
		mean, err = sel.FloatArg(args, secondArg, "mean")
		if err != nil {
			return sel.Value{}, err
		}
	}
	if len(args) == argsThree {
		stddev, err = positiveFloatArg(args, thirdArg, "standard deviation")
		if err != nil {
			return sel.Value{}, err
		}
	}
	return sel.NewDecimalValueFromFloat(calc.NormalCDF(x, mean, stddev))
}

func evalZScore(args []sel.Value) (sel.Value, error) {
	x, err := sel.FloatArg(args, 0, "x")
	if err != nil {
		return sel.Value{}, err
	}
	mean, err := sel.FloatArg(args, secondArg, "mean")
	if err != nil {
		return sel.Value{}, err
	}
	stddev, err := positiveFloatArg(args, thirdArg, "standard deviation")
	if err != nil {
		return sel.Value{}, err
	}
	return sel.NewDecimalValueFromFloat(calc.ZScore(x, mean, stddev))
}

func evalLog(args []sel.Value) (sel.Value, error) {
	value, err := positiveFloatArg(args, 0, "value")
	if err != nil {
		return sel.Value{}, err
	}
	return sel.NewDecimalValueFromFloat(calc.Log(value))
}

func evalExp(args []sel.Value) (sel.Value, error) {
	value, err := sel.FloatArg(args, 0, "value")
	if err != nil {
		return sel.Value{}, err
	}
	return sel.NewDecimalValueFromFloat(calc.Exp(value))
}

func evalPow(args []sel.Value) (sel.Value, error) {
	base, err := sel.FloatArg(args, 0, "base")
	if err != nil {
		return sel.Value{}, err
	}
	exponent, err := sel.FloatArg(args, secondArg, "exponent")
	if err != nil {
		return sel.Value{}, err
	}
	return sel.NewDecimalValueFromFloat(calc.Pow(base, exponent))
}
