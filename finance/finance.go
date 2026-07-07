// Package finance provides SEL's domain function library: loan and cashflow
// math, credit ratios, probability, day-count conventions, and policy
// decisions. These functions are plugins registered on an engine through
// sel.WithFunctionSpecs; the SEL language core contains none of them.
package finance

import (
	"fmt"

	"github.com/mikills/sel"
)

// Function names exposed by the finance package.
const (
	FunctionPMT                  = "pmt"
	FunctionRemainingBalance     = "remainingBalance"
	FunctionInterestPayment      = "interestPayment"
	FunctionPrincipalPayment     = "principalPayment"
	FunctionAmortizationSchedule = "amortizationSchedule"
	FunctionAPR                  = "apr"
	FunctionNPV                  = "npv"
	FunctionIRR                  = "irr"
	FunctionEffectiveAnnualRate  = "effectiveAnnualRate"

	FunctionDTI          = "dti"
	FunctionLTV          = "ltv"
	FunctionUtilization  = "utilization"
	FunctionExpectedLoss = "expectedLoss"
	FunctionRiskGrade    = "riskGrade"

	FunctionSigmoid                = "sigmoid"
	FunctionLogit                  = "logit"
	FunctionOdds                   = "odds"
	FunctionProbabilityFromOdds    = "probabilityFromOdds"
	FunctionBayesUpdate            = "bayesUpdate"
	FunctionBetaMean               = "betaMean"
	FunctionBetaPosteriorAlpha     = "betaPosteriorAlpha"
	FunctionBetaPosteriorBeta      = "betaPosteriorBeta"
	FunctionBetaBinomialPredictive = "betaBinomialPredictive"
	FunctionNormalCDF              = "normalCDF"
	FunctionZScore                 = "zScore"
	FunctionLog                    = "log"
	FunctionExp                    = "exp"
	FunctionPow                    = "pow"

	FunctionPercent = "percent"
	FunctionBPS     = "bps"
	FunctionRate    = "rate"

	FunctionMonthsBetween = "monthsBetween"
	FunctionAddMonths     = "addMonths"
	FunctionDayCount      = "dayCount"

	FunctionDecision = "decision"
	FunctionReason   = "reason"
	FunctionFailIf   = "failIf"
	FunctionGrade    = "grade"
)

// Argument-count bounds for FunctionSpec Min/MaxArgs fields.
const (
	argsOne      = 1
	argsTwo      = 2
	argsThree    = 3
	argsFour     = 4
	argsVariadic = -1
)

// Zero-based positional indexes for optional trailing arguments.
const (
	secondArg = 1
	thirdArg  = 2
	fourthArg = 3
)

// Functions returns the complete finance function library as sel.FunctionSpec
// values ready for sel.WithFunctionSpecs. The order is stable.
func Functions() []sel.FunctionSpec {
	specs := make([]sel.FunctionSpec, 0, 40)
	specs = append(specs, loanFunctions()...)
	specs = append(specs, creditFunctions()...)
	specs = append(specs, probabilityFunctions()...)
	specs = append(specs, dateFunctions()...)
	specs = append(specs, policyFunctions()...)
	return specs
}

// NewEngine builds an engine with the finance function library registered
// ahead of any caller-supplied options.
func NewEngine(options ...sel.EngineOption) *sel.Engine {
	combined := make([]sel.EngineOption, 0, len(options)+1)
	combined = append(combined, sel.WithFunctionSpecs(Functions()...))
	combined = append(combined, options...)
	return sel.NewEngine(combined...)
}

func positiveFloatArg(args []sel.Value, index int, name string) (float64, error) {
	value, err := sel.FloatArg(args, index, name)
	if err != nil {
		return 0, err
	}
	if value <= 0 {
		return 0, sel.InvalidArgument(fmt.Sprintf("%s must be greater than 0", name))
	}
	return value, nil
}

func positiveIntArg(args []sel.Value, index int, name string) (int64, error) {
	value, err := sel.IntArg(args, index, name)
	if err != nil {
		return 0, err
	}
	if value <= 0 {
		return 0, sel.InvalidArgument(fmt.Sprintf("%s must be greater than 0", name))
	}
	return value, nil
}

func nonNegativeIntArg(args []sel.Value, index int, name string) (int64, error) {
	value, err := sel.IntArg(args, index, name)
	if err != nil {
		return 0, err
	}
	if value < 0 {
		return 0, sel.InvalidArgument(fmt.Sprintf("%s must be non-negative", name))
	}
	return value, nil
}
