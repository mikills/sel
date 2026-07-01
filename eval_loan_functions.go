package sel

import (
	"fmt"

	seleval "github.com/mikills/sel/eval"
)

const fourthArgIndex = argCountThree

func evaluatePMTFunction(node *FunctionCallNode, context map[string]Value) (*EvaluationResult, error) {
	if err := requireArgumentCount(node, FunctionPMT, argCountThree); err != nil {
		return nil, err
	}
	rate, periods, principal, err := loanRatePeriodsPrincipal(node, context)
	if err != nil {
		return nil, err
	}
	payment := seleval.LoanPayment(rate, periods, principal)
	return decimalResultFromFloat(payment)
}

func evaluateRemainingBalanceFunction(node *FunctionCallNode, context map[string]Value) (*EvaluationResult, error) {
	if err := requireArgumentCount(node, FunctionRemainingBalance, argCountFour); err != nil {
		return nil, err
	}
	rate, periods, principal, err := loanRatePeriodsPrincipal(node, context)
	if err != nil {
		return nil, err
	}
	paidPeriods, err := nonNegativeIntArgument(node, context, fourthArgIndex, "paid periods")
	if err != nil {
		return nil, err
	}
	payment := seleval.LoanPayment(rate, periods, principal)
	balance := seleval.RemainingLoanBalance(rate, paidPeriods, principal, payment)
	return decimalResultFromFloat(balance)
}

func evaluateInterestPaymentFunction(node *FunctionCallNode, context map[string]Value) (*EvaluationResult, error) {
	return evaluatePaymentComponent(node, context, true)
}

func evaluatePrincipalPaymentFunction(node *FunctionCallNode, context map[string]Value) (*EvaluationResult, error) {
	return evaluatePaymentComponent(node, context, false)
}

func evaluatePaymentComponent(node *FunctionCallNode, context map[string]Value, interest bool) (*EvaluationResult, error) {
	if err := requireArgumentCount(node, componentFunctionName(interest), argCountFour); err != nil {
		return nil, err
	}
	rate, periods, principal, err := loanRatePeriodsPrincipal(node, context)
	if err != nil {
		return nil, err
	}
	period, err := positiveIntArgument(node, context, fourthArgIndex, "period")
	if err != nil {
		return nil, err
	}
	payment := seleval.LoanPayment(rate, periods, principal)
	priorBalance := seleval.RemainingLoanBalance(rate, period-1, principal, payment)
	interestPayment := priorBalance * rate
	if interest {
		return decimalResultFromFloat(interestPayment)
	}
	return decimalResultFromFloat(payment - interestPayment)
}

func componentFunctionName(interest bool) string {
	if interest {
		return FunctionInterestPayment
	}
	return FunctionPrincipalPayment
}

func evaluateAmortizationScheduleFunction(node *FunctionCallNode, context map[string]Value) (*EvaluationResult, error) {
	if err := requireArgumentRange(node, FunctionAmortizationSchedule, argCountThree, argCountFour); err != nil {
		return nil, err
	}
	rate, periods, principal, err := loanRatePeriodsPrincipal(node, context)
	if err != nil {
		return nil, err
	}
	maxRows := periods
	if len(node.Arguments) == argCountFour {
		maxRows, err = positiveIntArgument(node, context, fourthArgIndex, "max rows")
		if err != nil {
			return nil, err
		}
		if maxRows > periods {
			maxRows = periods
		}
	}
	return newEvaluationResult(ValueTypeArray, seleval.BuildAmortizationRows(rate, periods, principal, maxRows)), nil
}

func evaluateAPRFunction(node *FunctionCallNode, context map[string]Value) (*EvaluationResult, error) {
	if err := requireArgumentRange(node, FunctionAPR, argCountThree, argCountFour); err != nil {
		return nil, err
	}
	principal, err := positiveFloatArgument(node, context, 0, "principal")
	if err != nil {
		return nil, err
	}
	payment, err := positiveFloatArgument(node, context, 1, "payment")
	if err != nil {
		return nil, err
	}
	periods, err := positiveIntArgument(node, context, 2, "periods")
	if err != nil {
		return nil, err
	}
	paymentsPerYear := int64(12)
	if len(node.Arguments) == argCountFour {
		paymentsPerYear, err = positiveIntArgument(node, context, fourthArgIndex, "payments per year")
		if err != nil {
			return nil, err
		}
	}
	periodicRate := seleval.SolvePeriodicRate(principal, payment, periods)
	return decimalResultFromFloat(periodicRate * float64(paymentsPerYear))
}

func evaluateNPVFunction(node *FunctionCallNode, context map[string]Value) (*EvaluationResult, error) {
	if err := requireArgumentCount(node, FunctionNPV, 2); err != nil {
		return nil, err
	}
	rate, err := floatArgument(node, context, 0, "discount rate")
	if err != nil {
		return nil, err
	}
	cashflows, err := evaluatedArrayArgument(node, context, 1, "npv function requires cashflow array")
	if err != nil {
		return nil, err
	}
	amounts, err := cashflowFloats(cashflows)
	if err != nil {
		return nil, err
	}
	return decimalResultFromFloat(seleval.NetPresentValue(rate, amounts))
}

func evaluateIRRFunction(node *FunctionCallNode, context map[string]Value) (*EvaluationResult, error) {
	if err := requireArgumentCount(node, FunctionIRR, 1); err != nil {
		return nil, err
	}
	cashflows, err := evaluatedArrayArgument(node, context, 0, "irr function requires cashflow array")
	if err != nil {
		return nil, err
	}
	amounts, err := cashflowFloats(cashflows)
	if err != nil {
		return nil, err
	}
	return decimalResultFromFloat(seleval.InternalRateOfReturn(amounts))
}

func evaluateEffectiveAnnualRateFunction(node *FunctionCallNode, context map[string]Value) (*EvaluationResult, error) {
	if err := requireArgumentCount(node, FunctionEffectiveAnnualRate, 2); err != nil {
		return nil, err
	}
	nominalRate, err := floatArgument(node, context, 0, "nominal rate")
	if err != nil {
		return nil, err
	}
	compounds, err := positiveFloatArgument(node, context, 1, "compounds per year")
	if err != nil {
		return nil, err
	}
	return decimalResultFromFloat(seleval.EffectiveAnnualRate(nominalRate, compounds))
}

func loanRatePeriodsPrincipal(node *FunctionCallNode, context map[string]Value) (float64, int64, float64, error) {
	rate, err := floatArgument(node, context, 0, "periodic rate")
	if err != nil {
		return 0, 0, 0, err
	}
	periods, err := positiveIntArgument(node, context, 1, "periods")
	if err != nil {
		return 0, 0, 0, err
	}
	principal, err := positiveFloatArgument(node, context, 2, "principal")
	if err != nil {
		return 0, 0, 0, err
	}
	return rate, periods, principal, nil
}

func positiveIntArgument(node *FunctionCallNode, context map[string]Value, index int, name string) (int64, error) {
	value, err := integerFunctionArgument(node, context, index, name)
	if err != nil {
		return 0, err
	}
	if value <= 0 {
		return 0, fmt.Errorf("%s must be greater than 0", name)
	}
	return value, nil
}

func nonNegativeIntArgument(node *FunctionCallNode, context map[string]Value, index int, name string) (int64, error) {
	value, err := integerFunctionArgument(node, context, index, name)
	if err != nil {
		return 0, err
	}
	if value < 0 {
		return 0, fmt.Errorf("%s must be non-negative", name)
	}
	return value, nil
}

func cashflowFloats(values []any) ([]float64, error) {
	cashflows := make([]float64, len(values))
	for index, value := range values {
		cashflow, err := cashflowFloat(value)
		if err != nil {
			return nil, err
		}
		cashflows[index] = cashflow
	}
	return cashflows, nil
}

func cashflowFloat(value any) (float64, error) {
	decimal, err := decimalFromAny(value)
	if err != nil {
		return 0, fmt.Errorf("cashflow must be numeric: %w", err)
	}
	return decimalFloat64(decimal), nil
}
