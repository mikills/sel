package sel

import (
	"fmt"

	seleval "github.com/mikills/sel/eval"
)

const stddevArgIndex = 2

func evaluateSigmoidFunction(node *FunctionCallNode, context map[string]Value) (*EvaluationResult, error) {
	if err := requireArgumentCount(node, FunctionSigmoid, 1); err != nil {
		return nil, err
	}
	x, err := floatArgument(node, context, 0, "x")
	if err != nil {
		return nil, err
	}
	return decimalResultFromFloat(seleval.Sigmoid(x))
}

func evaluateLogitFunction(node *FunctionCallNode, context map[string]Value) (*EvaluationResult, error) {
	if err := requireArgumentCount(node, FunctionLogit, 1); err != nil {
		return nil, err
	}
	p, err := probabilityArgument(node, context, 0, "probability")
	if err != nil {
		return nil, err
	}
	return decimalResultFromFloat(seleval.Logit(p))
}

func evaluateOddsFunction(node *FunctionCallNode, context map[string]Value) (*EvaluationResult, error) {
	if err := requireArgumentCount(node, FunctionOdds, 1); err != nil {
		return nil, err
	}
	p, err := probabilityArgument(node, context, 0, "probability")
	if err != nil {
		return nil, err
	}
	return decimalResultFromFloat(seleval.Odds(p))
}

func evaluateProbabilityFromOddsFunction(node *FunctionCallNode, context map[string]Value) (*EvaluationResult, error) {
	if err := requireArgumentCount(node, FunctionProbabilityFromOdds, 1); err != nil {
		return nil, err
	}
	odds, err := floatArgument(node, context, 0, "odds")
	if err != nil {
		return nil, err
	}
	if odds < 0 {
		return nil, fmt.Errorf("odds must be non-negative")
	}
	return decimalResultFromFloat(seleval.ProbabilityFromOdds(odds))
}

func evaluateBayesUpdateFunction(node *FunctionCallNode, context map[string]Value) (*EvaluationResult, error) {
	if err := requireArgumentCount(node, FunctionBayesUpdate, 2); err != nil {
		return nil, err
	}
	prior, err := probabilityArgument(node, context, 0, "prior probability")
	if err != nil {
		return nil, err
	}
	likelihoodRatio, err := floatArgument(node, context, 1, "likelihood ratio")
	if err != nil {
		return nil, err
	}
	if likelihoodRatio < 0 {
		return nil, fmt.Errorf("likelihood ratio must be non-negative")
	}
	return decimalResultFromFloat(seleval.BayesUpdate(prior, likelihoodRatio))
}

func evaluateBetaMeanFunction(node *FunctionCallNode, context map[string]Value) (*EvaluationResult, error) {
	if err := requireArgumentCount(node, FunctionBetaMean, 2); err != nil {
		return nil, err
	}
	alpha, beta, err := betaShapeArguments(node, context)
	if err != nil {
		return nil, err
	}
	return decimalResultFromFloat(seleval.BetaMean(alpha, beta))
}

func evaluateBetaPosteriorAlphaFunction(node *FunctionCallNode, context map[string]Value) (*EvaluationResult, error) {
	if err := requireArgumentCount(node, FunctionBetaPosteriorAlpha, 2); err != nil {
		return nil, err
	}
	priorAlpha, err := floatArgument(node, context, 0, "prior alpha")
	if err != nil {
		return nil, err
	}
	successes, err := floatArgument(node, context, 1, "successes")
	if err != nil {
		return nil, err
	}
	return decimalResultFromFloat(seleval.BetaPosteriorAlpha(priorAlpha, successes))
}

func evaluateBetaPosteriorBetaFunction(node *FunctionCallNode, context map[string]Value) (*EvaluationResult, error) {
	if err := requireArgumentCount(node, FunctionBetaPosteriorBeta, 2); err != nil {
		return nil, err
	}
	priorBeta, err := floatArgument(node, context, 0, "prior beta")
	if err != nil {
		return nil, err
	}
	failures, err := floatArgument(node, context, 1, "failures")
	if err != nil {
		return nil, err
	}
	return decimalResultFromFloat(seleval.BetaPosteriorBeta(priorBeta, failures))
}

func evaluateBetaBinomialPredictiveFunction(node *FunctionCallNode, context map[string]Value) (*EvaluationResult, error) {
	if err := requireArgumentCount(node, FunctionBetaBinomialPredictive, argCountThree); err != nil {
		return nil, err
	}
	alpha, beta, err := betaShapeArguments(node, context)
	if err != nil {
		return nil, err
	}
	trials, err := floatArgument(node, context, 2, "trials")
	if err != nil {
		return nil, err
	}
	if trials < 0 {
		return nil, fmt.Errorf("trials must be non-negative")
	}
	return decimalResultFromFloat(trials * seleval.BetaMean(alpha, beta))
}

func evaluateNormalCDFFunction(node *FunctionCallNode, context map[string]Value) (*EvaluationResult, error) {
	if err := requireArgumentRange(node, FunctionNormalCDF, argCountOne, argCountThree); err != nil {
		return nil, err
	}
	x, err := floatArgument(node, context, 0, "x")
	if err != nil {
		return nil, err
	}
	mean := 0.0
	stddev := 1.0
	if len(node.Arguments) >= argCountTwo {
		mean, err = floatArgument(node, context, 1, "mean")
		if err != nil {
			return nil, err
		}
	}
	if len(node.Arguments) == argCountThree {
		stddev, err = positiveFloatArgument(node, context, stddevArgIndex, "standard deviation")
		if err != nil {
			return nil, err
		}
	}
	return decimalResultFromFloat(seleval.NormalCDF(x, mean, stddev))
}

func evaluateZScoreFunction(node *FunctionCallNode, context map[string]Value) (*EvaluationResult, error) {
	if err := requireArgumentCount(node, FunctionZScore, argCountThree); err != nil {
		return nil, err
	}
	x, err := floatArgument(node, context, 0, "x")
	if err != nil {
		return nil, err
	}
	mean, err := floatArgument(node, context, 1, "mean")
	if err != nil {
		return nil, err
	}
	stddev, err := positiveFloatArgument(node, context, stddevArgIndex, "standard deviation")
	if err != nil {
		return nil, err
	}
	return decimalResultFromFloat(seleval.ZScore(x, mean, stddev))
}

func evaluateLogFunction(node *FunctionCallNode, context map[string]Value) (*EvaluationResult, error) {
	if err := requireArgumentCount(node, FunctionLog, 1); err != nil {
		return nil, err
	}
	value, err := positiveFloatArgument(node, context, 0, "value")
	if err != nil {
		return nil, err
	}
	return decimalResultFromFloat(seleval.Log(value))
}

func evaluateExpFunction(node *FunctionCallNode, context map[string]Value) (*EvaluationResult, error) {
	if err := requireArgumentCount(node, FunctionExp, 1); err != nil {
		return nil, err
	}
	value, err := floatArgument(node, context, 0, "value")
	if err != nil {
		return nil, err
	}
	return decimalResultFromFloat(seleval.Exp(value))
}

func evaluatePowFunction(node *FunctionCallNode, context map[string]Value) (*EvaluationResult, error) {
	if err := requireArgumentCount(node, FunctionPow, 2); err != nil {
		return nil, err
	}
	base, err := floatArgument(node, context, 0, "base")
	if err != nil {
		return nil, err
	}
	exponent, err := floatArgument(node, context, 1, "exponent")
	if err != nil {
		return nil, err
	}
	return decimalResultFromFloat(seleval.Pow(base, exponent))
}

func probabilityArgument(node *FunctionCallNode, context map[string]Value, index int, name string) (float64, error) {
	value, err := floatArgument(node, context, index, name)
	if err != nil {
		return 0, err
	}
	if value <= 0 || value >= 1 {
		return 0, fmt.Errorf("%s must be greater than 0 and less than 1", name)
	}
	return value, nil
}

func positiveFloatArgument(node *FunctionCallNode, context map[string]Value, index int, name string) (float64, error) {
	value, err := floatArgument(node, context, index, name)
	if err != nil {
		return 0, err
	}
	if value <= 0 {
		return 0, fmt.Errorf("%s must be greater than 0", name)
	}
	return value, nil
}

func betaShapeArguments(node *FunctionCallNode, context map[string]Value) (float64, float64, error) {
	alpha, err := positiveFloatArgument(node, context, 0, "alpha")
	if err != nil {
		return 0, 0, err
	}
	beta, err := positiveFloatArgument(node, context, 1, "beta")
	if err != nil {
		return 0, 0, err
	}
	return alpha, beta, nil
}
